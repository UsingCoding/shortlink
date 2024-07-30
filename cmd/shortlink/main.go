package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/logging"
	"github.com/urfave/cli/v2"
)

const (
	appName = "shortlink"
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
		Commands: cli.Commands{
			service(logger, config),
			migrate(logger, config),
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
