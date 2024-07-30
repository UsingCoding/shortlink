package common

import (
	"context"
	"net/http"
	"time"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"github.com/oapi-codegen/runtime/strictmiddleware/nethttp"
)

func NewLoggingMiddleware(logger logging.Logger) nethttp.StrictHTTPMiddlewareFunc {
	return func(f nethttp.StrictHTTPHandlerFunc, operationID string) nethttp.StrictHTTPHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args interface{}) (interface{}, error) {
			start := time.Now()
			resp, err := f(ctx, w, r, args)
			duration := time.Since(start)
			l := logger.WithFields(logging.Fields{
				"durationNs":  duration,
				"duration":    duration.String(),
				"method":      r.Method,
				"operationID": operationID,
				"arguments":   args,
			})
			host, err2 := HostFromContext(ctx)
			if err2 == nil {
				l = l.WithField("host", host)
			}
			if err != nil {
				l.Error(err, "call failed")
			} else {
				l.Info("call finished")
			}
			return resp, err
		}
	}
}
