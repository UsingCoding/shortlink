package tokengenerator

import (
	"shortlink/pkg/shortlink/domain/service"

	"github.com/pkg/errors"
	"github.com/sqids/sqids-go"
)

const minLength = 8

func NewTokenGenerator() (service.TokenGenerator, error) {
	gen, err := sqids.New(sqids.Options{
		MinLength: minLength,
	})
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return &tokenGenerator{
		gen,
	}, nil
}

type tokenGenerator struct {
	*sqids.Sqids
}

func (generator tokenGenerator) Generate(id int64) (string, error) {
	token, err := generator.Encode([]uint64{uint64(id)})
	return token, errors.WithStack(err)
}
