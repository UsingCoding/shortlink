package main

import (
	"context"
	stderrors "errors"
	"net/http"
	"time"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"gitea.xscloud.ru/xscloud/golib/pkg/common/errors"
	"github.com/gorilla/mux"
	"github.com/oapi-codegen/runtime/strictmiddleware/nethttp"
	"github.com/urfave/cli/v2"
	"golang.org/x/sync/errgroup"

	"shortlink/api/server/admin"
	"shortlink/api/server/shortlink"
	"shortlink/pkg/shortlink/infrastructure"
	infraadmin "shortlink/pkg/shortlink/infrastructure/transport/admin"
	"shortlink/pkg/shortlink/infrastructure/transport/common"
	infrashortlink "shortlink/pkg/shortlink/infrastructure/transport/shortlink"
)

func service(logger logging.Logger, cnf *Config) *cli.Command {
	return &cli.Command{
		Name: "service",
		Before: func(c *cli.Context) error {
			err := migrateDatabaseAction(c.Context, cnf, logger)
			if err != nil {
				return err
			}
			err = migrateApplicationAction(c.Context, cnf, logger)
			if err != nil {
				return err
			}
			return nil
		},
		Action: func(c *cli.Context) error {
			return serviceAction(c.Context, cnf, logger)
		},
	}
}

func serviceAction(ctx context.Context, cnf *Config, logger logging.Logger) (err error) {
	connContainer, closer, err := newConnectionContainer(cnf)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, closer.Close())
	}()

	dependencyContainer, err := newDependencyContainer(connContainer, cnf)
	if err != nil {
		return err
	}

	adminServer := adminAPI(cnf.Service.AdminAPIAddr, dependencyContainer, logger)
	shortLinkServer := shortLinkAPI(cnf.Service.ShortLinkAPIAddr, dependencyContainer, logger)

	go func() {
		<-ctx.Done()
		graceCtx, cancel := context.WithTimeout(context.Background(), cnf.GracePeriod)
		defer cancel()
		shutdownErr := errors.Join(adminServer.Shutdown(graceCtx), shortLinkServer.Shutdown(graceCtx))
		if shutdownErr != nil {
			logger.Error(shutdownErr, "failed server shutdown")
		}
	}()

	errGroup := errgroup.Group{}
	errGroup.Go(func() error {
		err2 := adminServer.ListenAndServe()
		if err2 != nil && stderrors.Is(err2, http.ErrServerClosed) {
			return nil
		}
		return err2
	})
	errGroup.Go(func() error {
		err2 := shortLinkServer.ListenAndServe()
		if err2 != nil && stderrors.Is(err2, http.ErrServerClosed) {
			return nil
		}
		return err2
	})
	err = errGroup.Wait()
	return err
}

func adminAPI(addr string, container *infrastructure.DependencyContainer, logger logging.Logger) *http.Server {
	router := mux.NewRouter()
	router.PathPrefix("/api/admin/").Handler(
		admin.Handler(admin.NewStrictHandler(
			infraadmin.NewAPIServer(container),
			[]nethttp.StrictHTTPMiddlewareFunc{
				common.NewLoggingMiddleware(logger),
				infraadmin.NewErrorsMiddleware(),
				common.NewHostMiddleware(),
			},
		)),
	)
	router.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return &http.Server{
		Addr:         addr,
		Handler:      router,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	}
}

func shortLinkAPI(addr string, container *infrastructure.DependencyContainer, logger logging.Logger) *http.Server {
	router := mux.NewRouter()
	router.PathPrefix("/").Handler(
		shortlink.Handler(shortlink.NewStrictHandler(
			infrashortlink.NewAPIServer(container),
			[]nethttp.StrictHTTPMiddlewareFunc{
				common.NewLoggingMiddleware(logger),
				common.NewHostMiddleware(),
			},
		)),
	)

	return &http.Server{
		Addr:         addr,
		Handler:      router,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	}
}
