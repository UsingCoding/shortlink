package destinationhasher

import (
	"crypto/sha256"

	"shortlink/pkg/shortlink/domain/service"

	"github.com/pkg/errors"
)

func NewDestinationHasher() service.DestinationHasher {
	return &destinationHasher{}
}

type destinationHasher struct{}

func (d destinationHasher) Hash(destination string) ([]byte, error) {
	h := sha256.New()
	_, err := h.Write([]byte(destination))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return h.Sum(nil), nil
}
