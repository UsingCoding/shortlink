package unitofwork

import (
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"

	"shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/application/service"
	"shortlink/pkg/shortlink/domain/model"
	"shortlink/pkg/shortlink/infrastructure/mysql/repository"
)

func newRepositoryProviderBuilder(client mysql.ClientContext) service.RepositoryProvider {
	return &repositoryProvider{client: client}
}

type repositoryProvider struct {
	client mysql.ClientContext
}

func (provider repositoryProvider) ShortLinkRepository(ctx context.HostContext) model.ShortLinkRepository {
	return repository.NewShortLinkRepository(ctx, provider.client)
}
