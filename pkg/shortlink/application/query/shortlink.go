package query

import (
	"errors"

	"shortlink/pkg/shortlink/application/context"
)

var ErrShortLinkNotFound = errors.New("short link not found")

type ShortLinkDTO struct {
	Token       string
	Destination string
}

type ShortLinkQueryService interface {
	Destination(ctx context.HostContext, token string) (string, error)
	ListShortLinks(ctx context.HostContext) ([]ShortLinkDTO, error)
}
