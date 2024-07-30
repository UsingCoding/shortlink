package connectionpool

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/sharedpool"
)

type ConnectionPool interface {
	TransactionalConnection(ctx context.Context) (mysql.TransactionalConnection, error)
}

func NewConnectionFactory(client mysql.TransactionalClient) ConnectionPool {
	return &connectionFactory{
		pool: sharedpool.NewPool[context.Context, mysql.TransactionalConnection](
			func(ctx context.Context) (mysql.TransactionalConnection, sharedpool.WrappedValueReleaseFunc, error) {
				conn, err := client.Connection(ctx)
				if err != nil {
					return nil, nil, err
				}
				return conn, conn.Close, nil
			},
		),
	}
}

type connectionFactory struct {
	pool *sharedpool.Pool[context.Context, mysql.TransactionalConnection]
}

func (f *connectionFactory) TransactionalConnection(ctx context.Context) (mysql.TransactionalConnection, error) {
	sharedConnection, err := f.pool.Get(ctx)
	if err != nil {
		return nil, err
	}

	return &wrappedTransactionalConnection{
		TransactionalConnection: sharedConnection.Value(),
		releaseFunc:             sharedConnection.Release,
	}, nil
}

type wrappedTransactionalConnection struct {
	mysql.TransactionalConnection
	releaseFunc func() error
}

func (conn *wrappedTransactionalConnection) Close() error {
	return conn.releaseFunc()
}
