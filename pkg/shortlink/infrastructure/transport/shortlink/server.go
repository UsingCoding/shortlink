package shortlink

import (
	"context"

	"github.com/pkg/errors"

	"shortlink/api/server/shortlink"
	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/application/query"
	"shortlink/pkg/shortlink/application/service"
	"shortlink/pkg/shortlink/infrastructure"
	"shortlink/pkg/shortlink/infrastructure/transport/common"
)

type APIServer interface {
	shortlink.StrictServerInterface
}

func NewAPIServer(container *infrastructure.DependencyContainer) APIServer {
	return &server{container: container}
}

type server struct {
	container *infrastructure.DependencyContainer
}

func (s server) ShortLink(ctx context.Context, request shortlink.ShortLinkRequestObject) (shortlink.ShortLinkResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	switch {
	case errors.Is(err, service.ErrHostNotFound):
		return &shortlink.ShortLink404JSONResponse{
			ShortLinkNotFoundResponseJSONResponse: shortlink.ShortLinkNotFoundResponseJSONResponse(err.Error()),
		}, nil
	case err != nil:
		return nil, err
	}

	destination, err := s.container.ShortLinkQueryService.Destination(hostCtx, request.Token)
	switch {
	case errors.Is(err, query.ErrShortLinkNotFound):
		return &shortlink.ShortLink404JSONResponse{
			ShortLinkNotFoundResponseJSONResponse: shortlink.ShortLinkNotFoundResponseJSONResponse(err.Error()),
		}, nil
	case err != nil:
		return nil, err
	}

	return &shortlink.ShortLink302Response{
		Headers: shortlink.ShortLinkFoundResponseResponseHeaders{
			Location: destination,
		},
	}, nil
}

func (s server) hostContext(ctx context.Context) (appcontext.HostContext, error) {
	host, err := common.HostFromContext(ctx)
	if err != nil {
		return nil, err
	}
	hostID, err := s.container.HostService.HostID(ctx, host)
	if err != nil {
		return nil, err
	}
	return appcontext.NewHostContext(ctx, hostID), nil
}
