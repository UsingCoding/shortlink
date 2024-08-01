package main

import (
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/pkg/errors"
)

type Config struct {
	GracePeriod time.Duration `envconfig:"grace_period" default:"15s"`

	Service  Service  `envconfig:"service"`
	Database Database `envconfig:"database"`
}

type Service struct {
	BaseDomain       string `envconfig:"base_domain" required:"true"`
	AdminAPIAddr     string `envconfig:"admin_api_addr" default:":8081"`
	ShortLinkAPIAddr string `envconfig:"shortlink_api_addr" default:":8082"`
}

type Database struct {
	User                  string        `envconfig:"user" required:"true"`
	Password              string        `envconfig:"password" required:"true"`
	Host                  string        `envconfig:"host" required:"true"`
	Name                  string        `envconfig:"name" required:"true"`
	MaxConnections        int           `envconfig:"max_connections" default:"20"`
	ConnectionMaxLifeTime time.Duration `envconfig:"connection_max_life_time" default:"10m"`
	ConnectionMaxIdleTime time.Duration `envconfig:"connection_max_idle_time" default:"1m"`
}

func parseEnvs() (*Config, error) {
	c := &Config{}
	err := envconfig.Process(appName, c)
	return c, errors.WithStack(err)
}
