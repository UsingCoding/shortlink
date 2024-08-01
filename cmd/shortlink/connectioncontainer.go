package main

import (
	"fmt"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"

	"shortlink/pkg/common/infrastructure/mysql/connectionpool"
	commonio "shortlink/pkg/common/io"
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

	connectionFactory := connectionpool.NewConnectionFactory(connector.TransactionalClient())

	return &connectionContainer{
		connectionPool: connectionFactory,
		client:         connector.TransactionalClient(),
	}, closer, nil
}

type connectionContainer struct {
	connectionPool connectionpool.ConnectionPool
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
