package tests

import (
	"encoding/hex"
	"testing"

	"shortlink/pkg/shortlink/domain/model"
	"shortlink/pkg/shortlink/domain/service"
	"shortlink/pkg/shortlink/infrastructure/destinationhasher"
	"shortlink/pkg/shortlink/infrastructure/tokengenerator"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestShortLinkService(t *testing.T) {
	repo := newMockShortLinkRepository()
	generator, err := tokengenerator.NewTokenGenerator()
	assert.Nil(t, err)
	domainService := service.NewShortLink(repo, generator, destinationhasher.NewDestinationHasher())

	t.Run("create and remove", func(t *testing.T) {
		repo.reset()

		destination := "https://example.com/"
		token, err := domainService.Create(destination)
		assert.Nil(t, err)
		shortLink, err := repo.Find(model.ShortLinkSpecification{Token: &token})
		assert.Nil(t, err)
		assert.Equal(t, destination, shortLink.Destination)
		err = domainService.Remove(token)
		assert.Nil(t, err)
		assert.Equal(t, 0, len(repo.storage))
	})

	t.Run("create existed", func(t *testing.T) {
		repo.reset()

		destination := "https://example.com/"
		token1, err := domainService.Create(destination)
		assert.Nil(t, err)

		token2, err := domainService.Create(destination)
		assert.Nil(t, err)
		assert.Equal(t, token1, token2)
	})
}

func newMockShortLinkRepository() *mockShortLinkRepository {
	repo := &mockShortLinkRepository{}
	repo.reset()
	return repo
}

type mockShortLinkRepository struct {
	id             int64
	storage        map[int64]model.ShortLink
	destinationIDX map[string]int64
	tokenIDX       map[string]int64
}

func (m *mockShortLinkRepository) NextID() (int64, error) {
	id := m.id
	m.id++
	return id, nil
}

func (m *mockShortLinkRepository) Store(shortLink model.ShortLink) error {
	m.storage[shortLink.ID] = shortLink
	m.destinationIDX[hex.EncodeToString(shortLink.DestinationHash)] = shortLink.ID
	m.tokenIDX[shortLink.Token] = shortLink.ID
	return nil
}

func (m *mockShortLinkRepository) Find(spec model.ShortLinkSpecification) (*model.ShortLink, error) {
	if spec.ID != nil {
		if shortLink, ok := m.storage[*spec.ID]; ok {
			return &shortLink, nil
		}
		return nil, errors.WithStack(model.ErrShortLinkNotFound)
	}
	if spec.DestinationHash != nil {
		if id, ok := m.destinationIDX[hex.EncodeToString(*spec.DestinationHash)]; ok {
			shortLink := m.storage[id]
			return &shortLink, nil
		}
		return nil, errors.WithStack(model.ErrShortLinkNotFound)
	}
	if spec.Token != nil {
		if id, ok := m.tokenIDX[*spec.Token]; ok {
			shortLink := m.storage[id]
			return &shortLink, nil
		}
		return nil, errors.WithStack(model.ErrShortLinkNotFound)
	}
	return nil, errors.New("invalid specification")
}

func (m *mockShortLinkRepository) Remove(id int64) error {
	shortLink, ok := m.storage[id]
	if !ok {
		return errors.WithStack(model.ErrShortLinkNotFound)
	}
	delete(m.storage, id)
	delete(m.destinationIDX, shortLink.Destination)
	delete(m.tokenIDX, shortLink.Token)
	return nil
}

func (m *mockShortLinkRepository) reset() {
	m.id = 1
	m.storage = make(map[int64]model.ShortLink)
	m.destinationIDX = make(map[string]int64)
	m.tokenIDX = make(map[string]int64)
}
