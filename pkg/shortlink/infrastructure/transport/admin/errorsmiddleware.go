package admin

import (
	"context"
	"net/http"

	"shortlink/api/server/admin"
	"shortlink/pkg/shortlink/application/query"
	"shortlink/pkg/shortlink/application/service"
	"shortlink/pkg/shortlink/domain/model"
	"shortlink/pkg/shortlink/infrastructure/transport/common"

	"github.com/oapi-codegen/runtime/strictmiddleware/nethttp"
	"github.com/pkg/errors"
)

func NewErrorsMiddleware() nethttp.StrictHTTPMiddlewareFunc {
	return func(f nethttp.StrictHTTPHandlerFunc, _ string) nethttp.StrictHTTPHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args interface{}) (interface{}, error) {
			resp, err := f(ctx, w, r, args)
			switch errors.Cause(err) {
			case nil:
				return resp, nil
			case model.ErrShortLinkNotFound:
			case query.ErrShortLinkNotFound:
				return &admin.NotFoundResponseJSONResponse{
					Code: admin.TokenNotFound,
				}, nil
			case service.ErrHostNotFound:
				return &admin.NotFoundResponseJSONResponse{
					Code: admin.HostNotFound,
				}, nil
			case common.ErrHostNotFound:
			case common.ErrInvalidHost:
				return &admin.BadRequestResponseJSONResponse{
					Code:    admin.InvalidHost,
					Message: toOpt(err.Error()),
				}, nil
			}
			return nil, err
		}
	}
}

func toOpt[T any](v T) *T {
	return &v
}
