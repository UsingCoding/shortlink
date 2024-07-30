package unitofwork

import (
	"context"
	"time"

	"shortlink/pkg/common/infrastructure/mysql/connectionpool"
	"shortlink/pkg/common/infrastructure/mysql/lock"
	"shortlink/pkg/common/infrastructure/mysql/unitofwork"
	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/application/service"
)

func NewUnitOfWork(pool connectionpool.ConnectionPool) service.UnitOfWork {
	return &unitOfWork{
		uow: unitofwork.NewUnitOfWork(pool, newRepositoryProviderBuilder),
	}
}

type unitOfWork struct {
	uow unitofwork.UnitOfWork[service.RepositoryProvider]
}

func (u unitOfWork) Execute(ctx context.Context, callback func(provider service.RepositoryProvider) error) error {
	return u.uow.ExecuteWithUnitOfWork(ctx, callback)
}

func NewLockableUnitOfWork(pool connectionpool.ConnectionPool) service.LockableUnitOfWork {
	return &lockableUnitOfWork{
		uow: unitofwork.NewLockableUnitOfWork(
			unitofwork.NewUnitOfWork(pool, newRepositoryProviderBuilder),
			lock.NewLocker(pool),
		),
	}
}

type lockableUnitOfWork struct {
	uow unitofwork.LockableUnitOfWork[service.RepositoryProvider]
}

func (u lockableUnitOfWork) Execute(ctx appcontext.HostContext, lockName string, callback func(provider service.RepositoryProvider) error) error {
	const lockTimeout = time.Second * 5
	return u.uow.ExecuteWithLockableUnitOfWork(ctx, lockName, lockTimeout, callback)
}
