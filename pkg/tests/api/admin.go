package api

import (
	"context"
	"fmt"
	"net/http"

	"shortlink/api/server/admin"

	"github.com/pkg/errors"
)

type ShortLink struct {
	Token       string
	Destination string
}

type AdminAPI interface {
	ListShortLinks(ctx context.Context, host string) ([]ShortLink, error)
	CreateShortLink(ctx context.Context, host, destination string) (ShortLink, error)
	DeleteShortLink(ctx context.Context, host, shortLink string) error

	ListHosts(ctx context.Context) ([]string, error)
	AddHost(ctx context.Context, host string) error
	RemoveHost(ctx context.Context, host string) error
}

func NewAdminAPI(client admin.ClientWithResponsesInterface) AdminAPI {
	return &adminAPI{client: client}
}

type adminAPI struct {
	client admin.ClientWithResponsesInterface
}

func (api adminAPI) ListShortLinks(ctx context.Context, host string) ([]ShortLink, error) {
	r, err := api.client.ListShortLinksWithResponse(ctx, api.withHost(host))
	if err != nil {
		return nil, err
	}
	switch r.StatusCode() {
	case http.StatusOK:
		toShortLinks := func() []ShortLink {
			shortLinks := make([]ShortLink, 0, len(*r.JSON200))
			for _, shortLink := range *r.JSON200 {
				shortLinks = append(shortLinks, ShortLink{
					Token:       shortLink.Token,
					Destination: shortLink.Destination,
				})
			}
			return shortLinks
		}
		return toShortLinks(), nil
	default:
		return nil, errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) CreateShortLink(ctx context.Context, host, destination string) (ShortLink, error) {
	r, err := api.client.CreateShortLinkWithResponse(ctx, admin.CreateShortLinkJSONRequestBody{Destination: destination}, api.withHost(host))
	if err != nil {
		return ShortLink{}, errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusOK:
		return ShortLink{
			Token:       r.JSON200.Token,
			Destination: r.JSON200.Destination,
		}, nil
	case http.StatusBadRequest:
		return ShortLink{}, errors.Wrap(ErrBadRequest, fmt.Sprintf("code: %v; message: %v", r.JSON400.Code, r.JSON400.Message))
	case http.StatusNotFound:
		return ShortLink{}, errors.Wrap(ErrNotFound, fmt.Sprintf("code: %v", r.JSON404.Code))
	default:
		return ShortLink{}, errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) DeleteShortLink(ctx context.Context, host, shortLink string) error {
	r, err := api.client.DeleteShortLinkWithResponse(ctx, admin.DeleteShortLinkJSONRequestBody{Token: shortLink}, api.withHost(host))
	if err != nil {
		return errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusNoContent:
		return nil
	case http.StatusBadRequest:
		return errors.Wrap(ErrBadRequest, fmt.Sprintf("code: %v; message: %v", r.JSON400.Code, r.JSON400.Message))
	case http.StatusNotFound:
		return errors.Wrap(ErrNotFound, fmt.Sprintf("code: %v", r.JSON404.Code))
	default:
		return errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) ListHosts(ctx context.Context) ([]string, error) {
	r, err := api.client.ListHostsWithResponse(ctx)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusOK:
		return *r.JSON200, nil
	default:
		return nil, errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) AddHost(ctx context.Context, host string) error {
	r, err := api.client.AddHostWithResponse(ctx, admin.AddHostJSONRequestBody{Host: host})
	if err != nil {
		return errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusNoContent:
		return nil
	case http.StatusBadRequest:
		return errors.Wrap(ErrBadRequest, fmt.Sprintf("code: %v; message: %v", r.JSON400.Code, r.JSON400.Message))
	default:
		return errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) RemoveHost(ctx context.Context, host string) error {
	r, err := api.client.RemoveHostWithResponse(ctx, admin.RemoveHostJSONRequestBody{Host: host})
	if err != nil {
		return errors.WithStack(err)
	}
	switch r.StatusCode() {
	case http.StatusNoContent:
		return nil
	case http.StatusNotFound:
		return errors.Wrap(ErrNotFound, fmt.Sprintf("code: %v", r.JSON404.Code))
	default:
		return errors.Wrap(ErrUnexpectedStatusCode, fmt.Sprintf("statusCode: %v; body: %v", r.StatusCode(), string(r.Body)))
	}
}

func (api adminAPI) withHost(host string) admin.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("X-Forwarded-Host", host)
		return nil
	}
}
