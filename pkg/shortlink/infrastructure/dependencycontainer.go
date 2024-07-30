package infrastructure

import (
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"

	"shortlink/pkg/common/infrastructure/mysql/connectionpool"
	"shortlink/pkg/shortlink/application/query"
	"shortlink/pkg/shortlink/application/service"
	"shortlink/pkg/shortlink/infrastructure/config"
	"shortlink/pkg/shortlink/infrastructure/destinationhasher"
	infraquery "shortlink/pkg/shortlink/infrastructure/mysql/query"
	"shortlink/pkg/shortlink/infrastructure/mysql/storage"
	"shortlink/pkg/shortlink/infrastructure/mysql/unitofwork"
	"shortlink/pkg/shortlink/infrastructure/tokengenerator"
)

func NewDependencyContainer(
	client mysql.ClientContext,
	pool connectionpool.ConnectionPool,
	applicationConfig *config.Config,
) (*DependencyContainer, error) {
	lockableUnitOfWork := unitofwork.NewLockableUnitOfWork(pool)

	hostService := storage.NewHostStorage(client)

	tokenGenerator, err := tokengenerator.NewTokenGenerator()
	if err != nil {
		return nil, err
	}
	shortLinkService := service.NewShortLinkService(
		lockableUnitOfWork,
		service.NewShortLinkDomainServiceFactory(
			tokenGenerator,
			destinationhasher.NewDestinationHasher(),
		),
	)

	shortLinkQueryService := infraquery.NewShortLinkQueryService(client)

	return &DependencyContainer{
		HostService:           hostService,
		ShortLinkService:      shortLinkService,
		ShortLinkQueryService: shortLinkQueryService,
		Config:                applicationConfig,
	}, nil
}

type DependencyContainer struct {
	HostService           service.HostService
	ShortLinkService      service.ShortLinkService
	ShortLinkQueryService query.ShortLinkQueryService

	Config *config.Config
}
