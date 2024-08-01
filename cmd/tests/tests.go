package main

import (
	"net/http"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"github.com/urfave/cli/v2"

	"shortlink/api/server/admin"
	"shortlink/api/server/shortlink"
	"shortlink/pkg/tests/api"
	"shortlink/pkg/tests/testsuite"
)

func tests(logger logging.Logger, cnf *Config) *cli.Command {
	return &cli.Command{
		Name: "tests",
		Subcommands: cli.Commands{
			&cli.Command{
				Name: "all",
				Action: func(c *cli.Context) error {
					adminAPI, shortLinkAPI, err := initAPI(cnf)
					if err != nil {
						return err
					}
					functionalTests := testsuite.NewFunctionalTests(logger, adminAPI, shortLinkAPI)
					err = functionalTests.Run(c.Context, cnf.Service.BaseDomain)
					if err != nil {
						return err
					}
					performanceTests := testsuite.NewPerformanceTests(logger, adminAPI, shortLinkAPI)
					return performanceTests.Run(c.Context, cnf.PerfTests.Goroutines, cnf.PerfTests.Actions)
				},
			},
			&cli.Command{
				Name: "functional",
				Action: func(c *cli.Context) error {
					adminAPI, shortLinkAPI, err := initAPI(cnf)
					if err != nil {
						return err
					}
					functionalTests := testsuite.NewFunctionalTests(logger, adminAPI, shortLinkAPI)
					return functionalTests.Run(c.Context, cnf.Service.BaseDomain)
				},
			},
			&cli.Command{
				Name: "performance",
				Action: func(c *cli.Context) error {
					adminAPI, shortLinkAPI, err := initAPI(cnf)
					if err != nil {
						return err
					}
					performanceTests := testsuite.NewPerformanceTests(logger, adminAPI, shortLinkAPI)
					return performanceTests.Run(c.Context, cnf.PerfTests.Goroutines, cnf.PerfTests.Actions)
				},
			},
		},
	}
}

func initAPI(cnf *Config) (api.AdminAPI, api.ShortLinkAPI, error) {
	adminAPIClient, err := admin.NewClientWithResponses(cnf.Service.AdminAPIAddr)
	if err != nil {
		return nil, nil, err
	}
	shortLinkAPIClient, err := shortlink.NewClientWithResponses(
		cnf.Service.ShortLinkAPIAddr,
		shortlink.WithHTTPClient(&http.Client{
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}),
	)
	if err != nil {
		return nil, nil, err
	}
	return api.NewAdminAPI(adminAPIClient), api.NewShortLinkAPI(shortLinkAPIClient), nil
}
