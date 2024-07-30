package storage

import (
	"context"
	"database/sql"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"

	"shortlink/pkg/shortlink/application/service"
)

func NewHostStorage(client mysql.ClientContext) service.HostService {
	return &hostStorage{client: client}
}

type hostStorage struct {
	client mysql.ClientContext
}

func (s *hostStorage) ListHosts(ctx context.Context) ([]string, error) {
	const sqlQuery = `SELECT host FROM host`
	var hosts []string
	err := s.client.SelectContext(ctx, &hosts, sqlQuery)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return hosts, nil
}

func (s *hostStorage) AddHost(ctx context.Context, host string) error {
	if _, err := s.HostID(ctx, host); err == nil {
		return errors.WithStack(service.ErrHostAlreadyExists)
	}

	const sqlQuery = `INSERT INTO host (host) VALUES (?)`
	_, err := s.client.ExecContext(ctx, sqlQuery, host)
	return errors.WithStack(err)
}

func (s *hostStorage) DeleteHost(ctx context.Context, host string) error {
	const sqlQuery = `DELETE FROM host WHERE host=?`
	result, err := s.client.ExecContext(ctx, sqlQuery, host)
	if err != nil {
		return errors.WithStack(err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.WithStack(err)
	}
	if rowsAffected == 0 {
		return errors.WithStack(service.ErrHostNotFound)
	}
	return nil
}

func (s *hostStorage) HostID(ctx context.Context, host string) (int64, error) {
	const sqlQuery = `SELECT host_id FROM host WHERE host=?`
	var hostID int64
	err := s.client.GetContext(ctx, &hostID, sqlQuery, host)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.WithStack(service.ErrHostNotFound)
		}
		return 0, errors.WithStack(err)
	}
	return hostID, nil
}
