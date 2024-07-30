package query

import (
	"errors"

	"shortlink/pkg/shortlink/application/context"
)

var ErrShortLinkNotFound = errors.New("short link not found")

type ShortLinkQueryService interface {
	Destination(ctx context.HostContext, token string) (string, error)
}
