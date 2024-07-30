package repository

import (
	"database/sql"
	"strings"

	"shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/domain/model"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"
)

func NewShortLinkRepository(
	ctx context.HostContext,
	client mysql.ClientContext,
) model.ShortLinkRepository {
	return &shortLinkRepository{
		client: client,
		ctx:    ctx,
	}
}

type shortLinkRepository struct {
	client mysql.ClientContext
	ctx    context.HostContext
}

func (repo *shortLinkRepository) Find(spec model.ShortLinkSpecification) (*model.ShortLink, error) {
	const sqlQuery = `SELECT shortlink_id, destination, destination_hash, token FROM shortlink`
	condition, args := repo.buildConditions(spec)

	var shortLink sqlxShortLink
	err := repo.client.GetContext(repo.ctx, &shortLink, sqlQuery+" WHERE "+condition, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.WithStack(model.ErrShortLinkNotFound)
		}
		return nil, errors.WithStack(err)
	}
	return &model.ShortLink{
		ID:              shortLink.ID,
		Destination:     shortLink.Destination,
		DestinationHash: shortLink.DestinationHash,
		Token:           shortLink.Token,
	}, nil
}

func (repo *shortLinkRepository) Remove(id int64) error {
	const sqlQuery = `DELETE FROM shortlink WHERE host_id=? AND shortlink_id=?`
	_, err := repo.client.ExecContext(repo.ctx, sqlQuery, repo.ctx.HostID(), id)
	return errors.WithStack(err)
}

func (repo *shortLinkRepository) NextID() (int64, error) {
	const sqlQuery = `SELECT MAX(shortlink_id) FROM shortlink WHERE host_id = ?`
	var currentID sql.NullInt64
	err := repo.client.GetContext(repo.ctx, &currentID, sqlQuery, repo.ctx.HostID())
	if err != nil {
		return 0, errors.WithStack(err)
	}
	if !currentID.Valid {
		return 1, nil
	}
	return currentID.Int64 + 1, nil
}

func (repo *shortLinkRepository) Store(shortLink model.ShortLink) error {
	const sqlQuery = `INSERT INTO shortlink (host_id, shortlink_id, destination, destination_hash, token) VALUES (?,?,?,?,?)`
	_, err := repo.client.ExecContext(repo.ctx, sqlQuery, repo.ctx.HostID(), shortLink.ID, shortLink.Destination, shortLink.DestinationHash, shortLink.Token)
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

func (repo *shortLinkRepository) buildConditions(spec model.ShortLinkSpecification) (condition string, args []interface{}) {
	conditions := []string{"host_id=?"}
	args = append(args, repo.ctx.HostID())
	if spec.ID != nil {
		conditions = append(conditions, "shortlink_id=?")
		args = append(args, *spec.ID)
	}
	if spec.DestinationHash != nil {
		conditions = append(conditions, "destination_hash=?")
		args = append(args, *spec.DestinationHash)
	}
	if spec.Token != nil {
		conditions = append(conditions, "token=?")
		args = append(args, *spec.Token)
	}
	condition = strings.Join(conditions, " AND ")
	return condition, args
}

type sqlxShortLink struct {
	ID              int64  `db:"shortlink_id"`
	Destination     string `db:"destination"`
	DestinationHash []byte `db:"destination_hash"`
	Token           string `db:"token"`
}
