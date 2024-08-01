package application

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/migrator"

	"shortlink/pkg/shortlink/infrastructure"
)

func NewVersion1722281725(container *infrastructure.DependencyContainer) migrator.Migration {
	return &version1722281725{
		container: container,
	}
}

type version1722281725 struct {
	container *infrastructure.DependencyContainer
}

func (v version1722281725) Version() int64 {
	return 1722281725
}

func (v version1722281725) Description() string {
	return "add base domain to hosts"
}

func (v version1722281725) Up(ctx context.Context) error {
	return v.container.HostService.AddHost(ctx, v.container.Config.BaseDomain)
}
