package testsuite

import (
	"context"
	"fmt"
	"sync"

	"shortlink/pkg/tests/api"

	"gitea.xscloud.ru/xscloud/golib/pkg/application/logging"
	"gitea.xscloud.ru/xscloud/golib/pkg/common/errors"
	liberrors "github.com/pkg/errors"
)

func NewPerformanceTests(
	logger logging.Logger,
	adminAPI api.AdminAPI,
	shortLinkAPI api.ShortLinkAPI,
) *PerformanceTests {
	return &PerformanceTests{
		logger:       logger,
		adminAPI:     adminAPI,
		shortLinkAPI: shortLinkAPI,
	}
}

type PerformanceTests struct {
	logger logging.Logger

	adminAPI     api.AdminAPI
	shortLinkAPI api.ShortLinkAPI

	goroutines int
	actions    int
}

func (t PerformanceTests) Run(ctx context.Context, goroutines, actions int) error {
	t.goroutines = goroutines
	t.actions = actions

	testCases := map[string]func(ctx context.Context) error{
		"mass read write to many hosts": t.massRWToManyHostsShorLinks,
		"mass read write to host":       t.massRWToHostShorLinks,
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

func (t PerformanceTests) massRWToManyHostsShorLinks(ctx context.Context) error {
	testImpl := func(ctx context.Context, host string) (err error) {
		err = t.adminAPI.AddHost(ctx, host)
		if err != nil {
			return err
		}
		defer func() {
			err = errors.Join(err, t.adminAPI.RemoveHost(ctx, host))
		}()

		for i := 0; i < t.actions; i++ {
			shortLink, err2 := t.adminAPI.CreateShortLink(ctx, host, fmt.Sprintf("example.com/%v", i))
			if err2 != nil {
				return err2
			}
			_, err2 = t.shortLinkAPI.ShortLink(ctx, host, shortLink.Token)
			if err2 != nil {
				return err2
			}
		}
		return err
	}

	var errs []error
	mu := &sync.Mutex{}

	wg := &sync.WaitGroup{}
	for i := 0; i < t.goroutines; i++ {
		host := fmt.Sprintf("perf-test-%v.xscloud.dev", i)
		wg.Add(1)
		go func() {
			defer wg.Done()

			testErr := testImpl(ctx, host)
			if testErr != nil {
				mu.Lock()
				errs = append(errs, liberrors.Wrap(testErr, host))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func (t PerformanceTests) massRWToHostShorLinks(ctx context.Context) (err error) {
	const host = "perf-test.xscloud.dev"
	err = t.adminAPI.AddHost(ctx, host)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, t.adminAPI.RemoveHost(ctx, host))
	}()

	testImpl := func(ctx context.Context, goroutineID int) error {
		for i := 0; i < t.actions; i++ {
			shortLink, err2 := t.adminAPI.CreateShortLink(ctx, host, fmt.Sprintf("example.com/%v/%v", goroutineID, i))
			if err2 != nil {
				return err2
			}
			_, err2 = t.shortLinkAPI.ShortLink(ctx, host, shortLink.Token)
			if err2 != nil {
				return err2
			}
		}
		return nil
	}

	var errs []error
	mu := &sync.Mutex{}

	wg := &sync.WaitGroup{}
	for i := 0; i < t.goroutines; i++ {
		goroutineID := i
		wg.Add(1)
		go func() {
			defer wg.Done()

			testErr := testImpl(ctx, goroutineID)
			if testErr != nil {
				mu.Lock()
				errs = append(errs, liberrors.Wrapf(testErr, "goroutineID: %v", goroutineID))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}
