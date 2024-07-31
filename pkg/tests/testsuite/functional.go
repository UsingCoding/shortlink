package testsuite

import (
	"context"
	stderrors "errors"
	"fmt"
	"slices"

	"shortlink/pkg/tests/api"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
)

func NewFunctionalTests(
	logger logging.MainLogger,
	baseDomain string,
	adminAPI api.AdminAPI,
	shortLinkAPI api.ShortLinkAPI,
) *FunctionalTests {
	return &FunctionalTests{
		logger:       logger,
		baseDomain:   baseDomain,
		adminAPI:     adminAPI,
		shortLinkAPI: shortLinkAPI,
	}
}

type FunctionalTests struct {
	logger logging.MainLogger

	baseDomain string

	adminAPI     api.AdminAPI
	shortLinkAPI api.ShortLinkAPI
}

func (t FunctionalTests) Run(ctx context.Context) {
	testCases := map[string]func(ctx context.Context) bool{
		"Create new short link test case":      t.createNewShortLinkTestCase,
		"Create existing short link test case": t.createExistingShortLinkTestCase,
		"Add new host test case":               t.addNewHostTestCase,
	}

	allTestsCompleted := true
	for testName, testCase := range testCases {
		t.logger.Info("Running test: ", testName)
		testCompleted := testCase(ctx)
		if testCompleted {
			t.logger.Info("Test completed successfully")
		} else {
			t.logger.Info("Test failed")
		}
		allTestsCompleted = allTestsCompleted && testCompleted
	}
	if allTestsCompleted {
		t.logger.Info("All tests completed")
	} else {
		t.logger.FatalError(stderrors.New("tests finished with errors"))
	}
}

func (t FunctionalTests) createNewShortLinkTestCase(ctx context.Context) bool {
	defer func() {
		err := t.clearAllShortLinks(ctx, t.baseDomain)
		if err != nil {
			t.logger.FatalError(err)
		}
	}()

	const expectedDestination = "example.com"
	shortLink, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		t.logger.Error(err, "Failed to create short link")
		return false
	}
	destination, err := t.shortLinkAPI.ShortLink(ctx, t.baseDomain, shortLink.Token)
	if err != nil {
		t.logger.Error(err, "Failed to get destination from short link")
		return false
	}

	if destination != expectedDestination {
		t.logger.Error(fmt.Errorf("expected destination %s, got %s", expectedDestination, destination))
		return false
	}
	return true
}

func (t FunctionalTests) createExistingShortLinkTestCase(ctx context.Context) bool {
	defer func() {
		err := t.clearAllShortLinks(ctx, t.baseDomain)
		if err != nil {
			t.logger.FatalError(err)
		}
	}()

	const expectedDestination = "example.com"
	s1, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		t.logger.Error(err, "Failed to create short link")
		return false
	}

	s2, err := t.adminAPI.CreateShortLink(ctx, t.baseDomain, expectedDestination)
	if err != nil {
		t.logger.Error(err, "Failed to create short link")
		return false
	}
	if s1.Token != s2.Token {
		t.logger.Error(fmt.Errorf("expected token %s, got %s", s1.Token, s2.Token))
	}

	return true
}

func (t FunctionalTests) addNewHostTestCase(ctx context.Context) bool {
	const newHost = "example.com"
	err := t.adminAPI.AddHost(ctx, newHost)
	if err != nil {
		t.logger.Error(err, "Failed to add new host")
		return false
	}

	shortLink, err := t.adminAPI.CreateShortLink(ctx, newHost, newHost)
	if err != nil {
		t.logger.Error(err, "Failed to create short link")
		return false
	}

	destination, err := t.shortLinkAPI.ShortLink(ctx, newHost, shortLink.Token)
	if err != nil {
		t.logger.Error(err, "Failed to get destination from short link")
		return false
	}

	if destination != newHost {
		t.logger.Error(fmt.Errorf("expected destination %s, got %s", newHost, destination))
		return false
	}

	err = t.adminAPI.RemoveHost(ctx, newHost)
	if err != nil {
		t.logger.Error(err, "Failed to remove host")
		return false
	}

	hosts, err := t.adminAPI.ListHosts(ctx)
	if err != nil {
		t.logger.Error(err, "Failed to list hosts")
		return false
	}

	if slices.Contains(hosts, newHost) {
		t.logger.Error(fmt.Errorf("host %v already exists", newHost))
		return false
	}

	return true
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
