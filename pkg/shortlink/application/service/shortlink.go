package service

import (
	"fmt"

	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/domain/model"
	domainservice "shortlink/pkg/shortlink/domain/service"
)

type ShortLinkDomainServiceFactory interface {
	NewDomainService(repo model.ShortLinkRepository) domainservice.ShortLink
}

type ShortLinkService interface {
	Create(ctx appcontext.HostContext, destination string) (string, error)
	Delete(ctx appcontext.HostContext, token string) error
}

func NewShortLinkService(
	lockableUnitOfWork LockableUnitOfWork,
	shortLinkServiceFactory ShortLinkDomainServiceFactory,
) ShortLinkService {
	return &shortLinkService{
		lockableUnitOfWork:   lockableUnitOfWork,
		domainServiceFactory: shortLinkServiceFactory,
	}
}

type shortLinkService struct {
	lockableUnitOfWork   LockableUnitOfWork
	domainServiceFactory ShortLinkDomainServiceFactory
}

func (s *shortLinkService) Create(ctx appcontext.HostContext, destination string) (string, error) {
	var token string
	err := s.lockableUnitOfWork.Execute(ctx, domainLock(ctx.HostID()), func(provider RepositoryProvider) error {
		service := s.domainServiceFactory.NewDomainService(provider.ShortLinkRepository(ctx))
		t, err := service.Create(destination)
		if err != nil {
			return err
		}
		token = t
		return nil
	})
	return token, err
}

func (s *shortLinkService) Delete(ctx appcontext.HostContext, token string) error {
	return s.lockableUnitOfWork.Execute(ctx, domainLock(ctx.HostID()), func(provider RepositoryProvider) error {
		service := s.domainServiceFactory.NewDomainService(provider.ShortLinkRepository(ctx))
		return service.Remove(token)
	})
}

func domainLock(domainID int64) string {
	return fmt.Sprintf("domain_id_%v", domainID)
}
