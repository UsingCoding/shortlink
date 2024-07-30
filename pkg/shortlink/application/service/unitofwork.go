package service

import (
	stdcontext "context"

	"shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/domain/model"
)

type RepositoryProvider interface {
	ShortLinkRepository(ctx context.HostContext) model.ShortLinkRepository
}

type UnitOfWork interface {
	Execute(ctx stdcontext.Context, callback func(provider RepositoryProvider) error) error
}

type LockableUnitOfWork interface {
	Execute(ctx context.HostContext, lockName string, callback func(provider RepositoryProvider) error) error
}
