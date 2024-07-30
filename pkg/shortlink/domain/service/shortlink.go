package service

import (
	"shortlink/pkg/shortlink/domain/model"

	"github.com/pkg/errors"
)

type TokenGenerator interface {
	Generate(id int64) (string, error)
}

type DestinationHasher interface {
	Hash(destination string) ([]byte, error)
}

type ShortLink interface {
	Create(destination string) (string, error)
	Remove(token string) error
}

func NewShortLink(
	repository model.ShortLinkRepository,
	tokenGenerator TokenGenerator,
	destinationHasher DestinationHasher,
) ShortLink {
	return &shortLinkService{
		repository:        repository,
		tokenGenerator:    tokenGenerator,
		destinationHasher: destinationHasher,
	}
}

type shortLinkService struct {
	repository        model.ShortLinkRepository
	tokenGenerator    TokenGenerator
	destinationHasher DestinationHasher
}

func (service *shortLinkService) Create(destination string) (string, error) {
	destinationHash, err := service.destinationHasher.Hash(destination)
	if err != nil {
		return "", err
	}

	existedShortLink, err := service.repository.Find(model.ShortLinkSpecification{
		DestinationHash: &destinationHash,
	})
	if err != nil && !errors.Is(err, model.ErrShortLinkNotFound) {
		return "", err
	}
	if existedShortLink != nil {
		return existedShortLink.Token, nil
	}

	shortLinkID, err := service.repository.NextID()
	if err != nil {
		return "", err
	}
	token, err := service.tokenGenerator.Generate(shortLinkID)
	if err != nil {
		return "", err
	}
	err = service.repository.Store(model.ShortLink{
		ID:              shortLinkID,
		Token:           token,
		Destination:     destination,
		DestinationHash: destinationHash,
	})
	return token, err
}

func (service *shortLinkService) Remove(token string) error {
	shortLink, err := service.repository.Find(model.ShortLinkSpecification{
		Token: &token,
	})
	if err != nil {
		return err
	}
	return service.repository.Remove(shortLink.ID)
}
