package main

import (
	"fmt"

	commonio "gitea.xscloud.ru/xscloud/golib/pkg/common/io"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"
)

func newConnectionContainer(config *Config) (*connectionContainer, commonio.MultiCloser, error) {
	closer := commonio.NewMultiCloser()

	connector := mysql.NewConnector()
	err := connector.Open(dsn(config.Database), mysql.Config{
		MaxConnections:        config.Database.MaxConnections,
		ConnectionMaxLifeTime: config.Database.ConnectionMaxLifeTime,
		ConnectionMaxIdleTime: config.Database.ConnectionMaxIdleTime,
	})
	if err != nil {
		return nil, nil, errors.WithStack(err)
	}
	closer.AddCloser(connector)

	connectionFactory := mysql.NewConnectionPool(connector.TransactionalClient())

	return &connectionContainer{
		connectionPool: connectionFactory,
		client:         connector.TransactionalClient(),
	}, closer, nil
}

type connectionContainer struct {
	connectionPool mysql.ConnectionPool
	client         mysql.ClientContext
}

func dsn(config Database) string {
	return fmt.Sprintf(
		"%s:%s@(%s)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=true",
		config.User,
		config.Password,
		config.Host,
		config.Name,
	)
}
