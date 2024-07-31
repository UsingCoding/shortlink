package main

import (
	"github.com/kelseyhightower/envconfig"
	"github.com/pkg/errors"
)

type Config struct {
	Service Service `envconfig:"service"`
}

type Service struct {
	BaseDomain       string `envconfig:"base_domain" required:"true"`
	AdminAPIAddr     string `envconfig:"admin_api_addr" required:"true"`
	ShortLinkAPIAddr string `envconfig:"shortlink_api_addr" required:"true"`
}

func parseEnvs() (*Config, error) {
	c := &Config{}
	err := envconfig.Process(appName, c)
	return c, errors.WithStack(err)
}
