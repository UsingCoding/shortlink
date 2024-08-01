package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/logging"
	"github.com/cenkalti/backoff/v4"
	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"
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

	app := cli.App{
		Name: appName,
		Before: func(c *cli.Context) error {
			err = healthcheck(config.Service.AdminAPIAddr, time.Second*10)
			if err != nil {
				return errors.Wrap(err, "service unhealthy")
			}
			return nil
		},
		Commands: cli.Commands{
			tests(logger, config),
		},
	}

	err = app.RunContext(ctx, os.Args)
	if err != nil {
		logger.FatalError(err, "application stopped with error")
	}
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
