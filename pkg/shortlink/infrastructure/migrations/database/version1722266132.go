package database

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/migrator"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"
)

func NewVersion1722266132(client mysql.ClientContext) migrator.Migration {
	return &version1722266132{
		client: client,
	}
}

type version1722266132 struct {
	client mysql.ClientContext
}

func (v version1722266132) Version() int64 {
	return 1722266132
}

func (v version1722266132) Description() string {
	return "Create 'shortlink' table"
}

func (v version1722266132) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, `
		CREATE TABLE shortlink
		(
		    host_id          BIGINT     NOT NULL,
		    shortlink_id     BIGINT     NOT NULL,
		    destination      TEXT       NOT NULL,
		    destination_hash BINARY(32) NOT NULL,
		    token            VARCHAR(8) NOT NULL,
		    PRIMARY KEY (host_id, shortlink_id),
		    FOREIGN KEY (host_id) REFERENCES host (host_id) ON DELETE CASCADE,
		    INDEX              host_destination_idx (host_id, destination_hash),
		    INDEX              host_token_idx (host_id, token),
		    INDEX              host_idx (host_id)
		) 
		    ENGINE = InnoDB
		    CHARACTER SET = utf8mb4
		    COLLATE utf8mb4_unicode_ci
	`)
	return errors.WithStack(err)
}
