package application

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"gitea.xscloud.ru/xscloud/golib/pkg/common/errors"
	libmigrator "gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/migrator"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"

	"shortlink/pkg/shortlink/infrastructure"
)

type MigrationBuilderFunc func(container *infrastructure.DependencyContainer) libmigrator.Migration
type ReleaseConnectionFunc func() error

func NewApplicationMigrator(
	ctx context.Context,
	pool mysql.ConnectionPool,
	container *infrastructure.DependencyContainer,
	logger logging.Logger,
) (migrator libmigrator.Migrator, release ReleaseConnectionFunc, err error) {
	conn, err2 := pool.TransactionalConnection(ctx)
	if err2 != nil {
		return nil, nil, err2
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, conn.Close())
		}
	}()

	l := logger.WithField("migrator", "application")
	factory := libmigrator.NewMigratorFactory("application", conn, l)

	migrations := make([]libmigrator.Migration, 0, len(builderFunctions))
	for _, builder := range builderFunctions {
		migrations = append(migrations, builder(container))
	}

	migrator, err = factory.NewMigrator(ctx, migrations...)
	if err != nil {
		return nil, nil, err
	}
	return migrator, conn.Close, nil
}

var builderFunctions = []MigrationBuilderFunc{
	NewVersion1722281725,
}
