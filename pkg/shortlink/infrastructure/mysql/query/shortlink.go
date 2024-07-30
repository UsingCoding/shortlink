package query

import (
	"database/sql"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/mysql"
	"github.com/pkg/errors"

	appcontext "shortlink/pkg/shortlink/application/context"
	"shortlink/pkg/shortlink/application/query"
)

func NewShortLinkQueryService(client mysql.ClientContext) query.ShortLinkQueryService {
	return &shortLinkQueryService{client: client}
}

type shortLinkQueryService struct {
	client mysql.ClientContext
}

func (s *shortLinkQueryService) Destination(ctx appcontext.HostContext, token string) (string, error) {
	const sqlQuery = `SELECT destination FROM shortlink WHERE host_id=? AND token=?`
	var destination string
	err := s.client.GetContext(ctx, &destination, sqlQuery, ctx.HostID(), token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.WithStack(query.ErrShortLinkNotFound)
		}
		return "", errors.WithStack(err)
	}
	return destination, nil
}
