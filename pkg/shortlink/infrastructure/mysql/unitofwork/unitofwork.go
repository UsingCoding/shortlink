package unitofwork

import (
	"context"
	"time"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"

	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/application/service"
)

func NewUnitOfWork(pool mysql.ConnectionPool) service.UnitOfWork {
	return &unitOfWork{
		uow: mysql.NewUnitOfWork(pool, newRepositoryProviderBuilder),
	}
}

type unitOfWork struct {
	uow mysql.UnitOfWork[service.RepositoryProvider]
}

func (u unitOfWork) Execute(ctx context.Context, callback func(provider service.RepositoryProvider) error) error {
	return u.uow.ExecuteWithUnitOfWork(ctx, callback)
}

func NewLockableUnitOfWork(pool mysql.ConnectionPool) service.LockableUnitOfWork {
	return &lockableUnitOfWork{
		uow: mysql.NewLockableUnitOfWork(
			mysql.NewUnitOfWork(pool, newRepositoryProviderBuilder),
			mysql.NewLocker(pool),
		),
	}
}

type lockableUnitOfWork struct {
	uow mysql.LockableUnitOfWork[service.RepositoryProvider]
}

func (u lockableUnitOfWork) Execute(ctx appcontext.HostContext, lockName string, callback func(provider service.RepositoryProvider) error) error {
	const lockTimeout = time.Second * 5
	return u.uow.ExecuteWithLockableUnitOfWork(ctx, lockName, lockTimeout, callback)
}
