package api

import (
	"context"
	"fmt"
	"net/http"

	"shortlink/api/server/shortlink"

	"github.com/pkg/errors"
)

type ShortLinkAPI interface {
	ShortLink(ctx context.Context, host, shortLink string) (string, error)
}

func NewShortLinkAPI(client shortlink.ClientWithResponsesInterface) ShortLinkAPI {
	return &shortLinkAPI{
		client: client,
	}
}

type shortLinkAPI struct {
	client shortlink.ClientWithResponsesInterface
}

func (api shortLinkAPI) ShortLink(ctx context.Context, host, shortLink string) (string, error) {
	r, err := api.client.ShortLinkWithResponse(ctx, shortLink, api.withHost(host))
	if err != nil {
		return "", errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusFound:
		return r.HTTPResponse.Header.Get("Location"), nil
	default:
		return "", errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api shortLinkAPI) withHost(host string) shortlink.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("X-Forwarded-Host", host)
		return nil
	}
}
