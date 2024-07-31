package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shortlink/api/server/admin"
	"shortlink/api/server/shortlink"
	"shortlink/pkg/tests/api"
	"shortlink/pkg/tests/testsuite"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/logging"
	"github.com/cenkalti/backoff/v4"
)

const (
	appName = "tests"
)

func main() {
	logger := logging.NewJSONLogger(&logging.Config{AppName: appName})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = listenOSTermSignalsContext(ctx)

	config, err := parseEnvs()
	if err != nil {
		logger.FatalError(err, "failed to parse envs")
	}

	err = healthcheck(config.Service.AdminAPIAddr, time.Second*5)
	if err != nil {
		logger.FatalError(err, "service unhealthy")
	}

	adminAPIClient, err := admin.NewClientWithResponses(config.Service.AdminAPIAddr)
	if err != nil {
		logger.FatalError(err, "failed to create admin API client")
	}
	shortLinkAPIClient, err := shortlink.NewClientWithResponses(
		config.Service.ShortLinkAPIAddr,
		shortlink.WithHTTPClient(&http.Client{
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}),
	)
	if err != nil {
		logger.FatalError(err, "failed to create short link API client")
	}

	adminAPI := api.NewAdminAPI(adminAPIClient)
	shortLinkAPI := api.NewShortLinkAPI(shortLinkAPIClient)

	functionalTests := testsuite.NewFunctionalTests(logger, config.Service.BaseDomain, adminAPI, shortLinkAPI)
	functionalTests.Run(ctx)
}

func listenOSTermSignalsContext(ctx context.Context) context.Context {
	var cancelFunc context.CancelFunc
	ctx, cancelFunc = context.WithCancel(ctx)
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
		select {
		case <-ch:
			cancelFunc()
		case <-ctx.Done():
			return
		}
	}()
	return ctx
}

func healthcheck(address string, maxInterval time.Duration) error {
	const healthcheckURL = "/healthz"
	return backoff.Retry(func() error {
		resp, err := http.DefaultClient.Get(address + healthcheckURL)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code %d", resp.StatusCode)
		}
		return nil
	}, backoff.NewExponentialBackOff(backoff.WithMaxInterval(maxInterval)))
}
