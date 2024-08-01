package main

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"gitea.xscloud.ru/xscloud/golib/pkg/common/errors"
	commonio "gitea.xscloud.ru/xscloud/golib/pkg/common/io"
	"github.com/urfave/cli/v2"

	"shortlink/pkg/shortlink/infrastructure/migrations/application"
	"shortlink/pkg/shortlink/infrastructure/migrations/database"
)

func migrate(logger logging.Logger, cnf *Config) *cli.Command {
	return &cli.Command{
		Name: "migrate",
		Subcommands: cli.Commands{
			&cli.Command{
				Name: "database",
				Action: func(c *cli.Context) error {
					return migrateDatabaseAction(c.Context, cnf, logger)
				},
			},
			&cli.Command{
				Name: "application",
				Action: func(c *cli.Context) error {
					return migrateApplicationAction(c.Context, cnf, logger)
				},
			},
		},
	}
}

func migrateDatabaseAction(ctx context.Context, cnf *Config, logger logging.Logger) (err error) {
	connContainer, closer, err := newConnectionContainer(cnf)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, closer.Close())
	}()

	migrator, release, err := database.NewDatabaseMigrator(ctx, connContainer.connectionPool, logger)
	if err != nil {
		return err
	}
	closer.AddCloser(commonio.CloserFunc(release))

	err = migrator.Migrate()
	return err
}

func migrateApplicationAction(ctx context.Context, cnf *Config, logger logging.Logger) (err error) {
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

	migrator, release, err := application.NewApplicationMigrator(ctx, connContainer.connectionPool, dependencyContainer, logger)
	if err != nil {
		return err
	}
	closer.AddCloser(commonio.CloserFunc(release))

	err = migrator.Migrate()
	return err
}
