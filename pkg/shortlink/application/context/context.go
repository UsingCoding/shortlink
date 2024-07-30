package context

import (
	"context"
)

type HostContext interface {
	context.Context
	HostID() int64
}

func NewHostContext(ctx context.Context, hostID int64) HostContext {
	return &hostContext{
		Context: ctx,
		hostID:  hostID,
	}
}

type hostContext struct {
	context.Context
	hostID int64
}

func (c hostContext) HostID() int64 {
	return c.hostID
}
