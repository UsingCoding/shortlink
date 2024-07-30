package service

import (
	"shortlink/pkg/shortlink/domain/model"
	"shortlink/pkg/shortlink/domain/service"
)

func NewShortLinkDomainServiceFactory(
	tokenGenerator service.TokenGenerator,
	destinationHasher service.DestinationHasher,
) ShortLinkDomainServiceFactory {
	return &shortLinkDomainServiceFactory{
		tokenGenerator:    tokenGenerator,
		destinationHasher: destinationHasher,
	}
}

type shortLinkDomainServiceFactory struct {
	tokenGenerator    service.TokenGenerator
	destinationHasher service.DestinationHasher
}

func (s shortLinkDomainServiceFactory) NewDomainService(repo model.ShortLinkRepository) service.ShortLink {
	return service.NewShortLink(repo, s.tokenGenerator, s.destinationHasher)
}
