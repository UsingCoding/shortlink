package service

import (
	"context"
	stderrors "errors"
)

var (
	ErrHostNotFound      = stderrors.New("host not found")
	ErrHostAlreadyExists = stderrors.New("host already exists")
)

type HostService interface {
	HostID(ctx context.Context, host string) (int64, error)
	AddHost(ctx context.Context, host string) error
	DeleteHost(ctx context.Context, host string) error
	ListHosts(ctx context.Context) ([]string, error)
}
