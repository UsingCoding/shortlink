package testsuite

import (
	"context"
	"fmt"
	"slices"

	"shortlink/pkg/tests/api"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"gitea.xscloud.ru/xscloud/golib/pkg/common/errors"
	liberrors "github.com/pkg/errors"
)

func NewFunctionalTests(
	logger logging.Logger,
	adminAPI api.AdminAPI,
	shortLinkAPI api.ShortLinkAPI,
) *FunctionalTests {
	return &FunctionalTests{
		logger:       logger,
		adminAPI:     adminAPI,
		shortLinkAPI: shortLinkAPI,
	}
}

type FunctionalTests struct {
	logger logging.Logger

	baseDomain string

	adminAPI     api.AdminAPI
	shortLinkAPI api.ShortLinkAPI
}

func (t FunctionalTests) Run(ctx context.Context, baseDomain string) error {
	t.baseDomain = baseDomain

	testCases := map[string]func(ctx context.Context) error{
		"create new short link test case":      t.createNewShortLinkTestCase,
		"create existing short link test case": t.createExistingShortLinkTestCase,
		"add new host test case":               t.addNewHostTestCase,
	}

	var errs []error
	for name, testCase := range testCases {
		t.logger.Info("running test case: " + name)
		if err := testCase(ctx); err != nil {
			errs = append(errs, liberrors.Wrap(err, name))
			t.logger.Error(err, "test failed")
		} else {
			t.logger.Info("test complete")
		}
	}

	return errors.Join(errs...)
}

func (t FunctionalTests) createNewShortLinkTestCase(ctx context.Context) (err error) {
	defer func() {
		err = errors.Join(err, t.clearAllShortLinks(ctx, t.baseDomain))
	}()

	const expectedDestination = "example.com"
	shortLink, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		return err
	}
	destination, err := t.shortLinkAPI.ShortLink(ctx, t.baseDomain, shortLink.Token)
	if err != nil {
		return err
	}

	if destination != expectedDestination {
		return fmt.Errorf("expected %s got %s", expectedDestination, destination)
	}
	return nil
}

func (t FunctionalTests) createExistingShortLinkTestCase(ctx context.Context) (err error) {
	defer func() {
		err = errors.Join(err, t.clearAllShortLinks(ctx, t.baseDomain))
	}()

	const expectedDestination = "example.com"
	s1, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		return err
	}

	s2, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		return err
	}
	if s1.Token != s2.Token {
		return fmt.Errorf("expected token %s, got %s", s1.Token, s2.Token)
	}

	return nil
}

func (t FunctionalTests) addNewHostTestCase(ctx context.Context) error {
	const newHost = "example.com"
	err := t.adminAPI.AddHost(ctx, newHost)
	if err != nil {
		return err
	}

	shortLink, err := t.adminAPI.CreateShortLink(ctx, newHost, newHost)
	if err != nil {
		return err
	}

	destination, err := t.shortLinkAPI.ShortLink(ctx, newHost, shortLink.Token)
	if err != nil {
		return err
	}

	if destination != newHost {
		return fmt.Errorf("expected destination %s, got %s", newHost, destination)
	}

	err = t.adminAPI.RemoveHost(ctx, newHost)
	if err != nil {
		return err
	}

	hosts, err := t.adminAPI.ListHosts(ctx)
	if err != nil {
		return err
	}

	if slices.Contains(hosts, newHost) {
		return fmt.Errorf("host %v already exists", newHost)
	}

	return nil
}

func (t FunctionalTests) clearAllShortLinks(ctx context.Context, domain string) error {
	shortLinks, err := t.adminAPI.ListShortLinks(ctx, domain)
	if err != nil {
		return err
	}
	for _, shortLink := range shortLinks {
		err = t.adminAPI.DeleteShortLink(ctx, domain, shortLink.Token)
		if err != nil {
			return err
		}
	}
	return nil
}
