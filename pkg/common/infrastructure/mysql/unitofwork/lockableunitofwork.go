package unitofwork

import (
	"time"

	"shortlink/pkg/common/infrastructure/mysql/lock"
	"shortlink/pkg/shortlink/application/context"
)

type LockableUnitOfWork[RepositoryProvider any] interface {
	ExecuteWithLockableUnitOfWork(ctx context.HostContext, lockName string, lockTimeout time.Duration, callback func(provider RepositoryProvider) error) error
}

func NewLockableUnitOfWork[RepositoryProvider any](
	unitOfWork UnitOfWork[RepositoryProvider],
	locker lock.Locker,
) LockableUnitOfWork[RepositoryProvider] {
	return &lockableUnitOfWork[RepositoryProvider]{
		unitOfWork: unitOfWork,
		locker:     locker,
	}
}

type lockableUnitOfWork[RepositoryProvider any] struct {
	unitOfWork UnitOfWork[RepositoryProvider]
	locker     lock.Locker
}

func (uow lockableUnitOfWork[RepositoryProvider]) ExecuteWithLockableUnitOfWork(ctx context.HostContext, lockName string, lockTimeout time.Duration, callback func(provider RepositoryProvider) error) error {
	return uow.locker.ExecuteWithLock(ctx, lockName, lockTimeout, func() error {
		return uow.unitOfWork.ExecuteWithUnitOfWork(ctx, callback)
	})
}
