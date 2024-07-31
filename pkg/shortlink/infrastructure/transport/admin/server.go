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

func (s server) CreateShortLink(ctx context.Context, request admin.CreateShortLinkRequestObject) (admin.CreateShortLinkResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	if err != nil {
		return nil, err
	}
	shortLinkToken, err := s.container.ShortLinkService.Create(hostCtx, request.Body.Destination)
	if err != nil {
		return nil, err
	}
	return &admin.CreateShortLink200JSONResponse{
		Destination: request.Body.Destination,
		Token:       shortLinkToken,
	}, nil
}

func (s server) DeleteShortLink(ctx context.Context, request admin.DeleteShortLinkRequestObject) (admin.DeleteShortLinkResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	if err != nil {
		return nil, err
	}
	err = s.container.ShortLinkService.Delete(hostCtx, request.Body.Token)
	if err != nil {
		return nil, err
	}
	return &admin.DeleteShortLink204Response{}, nil
}

func (s server) ListShortLinks(ctx context.Context, _ admin.ListShortLinksRequestObject) (admin.ListShortLinksResponseObject, error) {
	hostCtx, err := s.hostContext(ctx)
	if err != nil {
		return nil, err
	}
	shortLinkDTOs, err := s.container.ShortLinkQueryService.ListShortLinks(hostCtx)
	if err != nil {
		return nil, err
	}
	toAPIShortLinks := func() []admin.ShortLink {
		shortLinks := make([]admin.ShortLink, 0, len(shortLinkDTOs))
		for _, shortLinkDTO := range shortLinkDTOs {
			shortLinks = append(shortLinks, admin.ShortLink{
				Token:       shortLinkDTO.Token,
				Destination: shortLinkDTO.Destination,
			})
		}
		return shortLinks
	}
	return admin.ListShortLinks200JSONResponse(toAPIShortLinks()), nil
}

func (s server) AddHost(ctx context.Context, request admin.AddHostRequestObject) (admin.AddHostResponseObject, error) {
	err := s.container.HostService.AddHost(ctx, request.Body.Host)
	if err != nil {
		return nil, err
	}
	return &admin.AddHost204Response{}, nil
}

func (s server) RemoveHost(ctx context.Context, request admin.RemoveHostRequestObject) (admin.RemoveHostResponseObject, error) {
	err := s.container.HostService.DeleteHost(ctx, request.Body.Host)
	if err != nil {
		return nil, err
	}
	return &admin.RemoveHost204Response{}, nil
}

func (s server) ListHosts(ctx context.Context, _ admin.ListHostsRequestObject) (admin.ListHostsResponseObject, error) {
	hosts, err := s.container.HostService.ListHosts(ctx)
	if err != nil {
		return nil, err
	}
	return admin.ListHosts200JSONResponse(hosts), nil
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
