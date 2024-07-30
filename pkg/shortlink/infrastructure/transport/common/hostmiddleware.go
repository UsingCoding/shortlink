package common

import (
	"context"
	stderrors "errors"
	"net/http"

	"github.com/oapi-codegen/runtime/strictmiddleware/nethttp"
	"github.com/pkg/errors"
)

var (
	ErrHostNotFound = stderrors.New("host not found")
	ErrInvalidHost  = stderrors.New("invalid host")
)

func NewHostMiddleware() nethttp.StrictHTTPMiddlewareFunc {
	return func(f nethttp.StrictHTTPHandlerFunc, _ string) nethttp.StrictHTTPHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args interface{}) (interface{}, error) {
			host := r.Header.Get("X-Forwarded-Host")
			if host == "" {
				host = r.Header.Get("Host")
			}
			ctx = hostToContext(ctx, host)
			return f(ctx, w, r, args)
		}
	}
}

var hostKey = struct{}{}

func hostToContext(ctx context.Context, host string) context.Context {
	return context.WithValue(ctx, hostKey, host)
}

func HostFromContext(ctx context.Context) (string, error) {
	h := ctx.Value(hostKey)
	if host, ok := h.(string); ok {
		if host != "" {
			return host, nil
		}
		return "", errors.Wrap(ErrInvalidHost, "host cannot be empty")
	}
	return "", errors.WithStack(ErrHostNotFound)
}
