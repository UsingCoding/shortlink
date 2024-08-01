package database

import (
	"context"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/migrator"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"
)

func NewVersion1722266003(client mysql.ClientContext) migrator.Migration {
	return &version1722266003{
		client: client,
	}
}

type version1722266003 struct {
	client mysql.ClientContext
}

func (v version1722266003) Version() int64 {
	return 1722266003
}

func (v version1722266003) Description() string {
	return "Create 'host' table"
}

func (v version1722266003) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, `
		CREATE TABLE host
		(
		    host_id BIGINT       NOT NULL AUTO_INCREMENT,
		    host    VARCHAR(255) NOT NULL,
		    PRIMARY KEY (host_id),
		    INDEX     host_idx (host)
		)
		    ENGINE = InnoDB
		    CHARACTER SET = utf8mb4
		    COLLATE utf8mb4_unicode_ci
	`)
	return errors.WithStack(err)
}
