package admin

import (
	"context"

	"shortlink/api/server/admin"
	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/infrastructure"
	"shortlink/pkg/shortlink/infrastructure/transport/common"
)

type APIServer interface {
	admin.StrictServerInterface
}

func NewAPIServer(container *infrastructure.DependencyContainer) APIServer {
	return &server{container: container}
}

type server struct {
	container *infrastructure.DependencyContainer
}

func (s server) CreateShortlink(ctx context.Context, request admin.CreateShortlinkRequestObject) (admin.CreateShortlinkResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	if err != nil {
		return nil, err
	}
	shortLinkToken, err := s.container.ShortLinkService.Create(hostCtx, request.Body.Destination)
	if err != nil {
		return nil, err
	}
	return &admin.CreateShortlink200JSONResponse{
		Destintaion: request.Body.Destination,
		Token:       shortLinkToken,
	}, nil
}

func (s server) DeleteShortlink(ctx context.Context, request admin.DeleteShortlinkRequestObject) (admin.DeleteShortlinkResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	if err != nil {
		return nil, err
	}
	err = s.container.ShortLinkService.Delete(hostCtx, request.Body.Token)
	if err != nil {
		return nil, err
	}
	return &admin.DeleteShortlink204Response{}, nil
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
