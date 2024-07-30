package main

import (
	"shortlink/pkg/shortlink/infrastructure"
	appconfig "shortlink/pkg/shortlink/infrastructure/config"
)

func newDependencyContainer(connContainer *connectionContainer, config *Config) (*infrastructure.DependencyContainer, error) {
	dependencyContainer, err := infrastructure.NewDependencyContainer(
		connContainer.client,
		connContainer.connectionPool,
		&appconfig.Config{
			BaseDomain: config.Service.BaseDomain,
		},
	)
	if err != nil {
		return nil, err
	}
	return dependencyContainer, nil
}
