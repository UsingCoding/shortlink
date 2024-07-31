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

func (s *shortLinkQueryService) ListShortLinks(ctx appcontext.HostContext) ([]query.ShortLinkDTO, error) {
	const sqlQuery = `SELECT token, destination FROM shortlink WHERE host_id=?`
	var shortLinks []struct {
		Token       string `db:"token"`
		Destination string `db:"destination"`
	}
	err := s.client.SelectContext(ctx, &shortLinks, sqlQuery, ctx.HostID())
	if err != nil {
		return nil, errors.WithStack(err)
	}
	toDTOs := func() []query.ShortLinkDTO {
		dtos := make([]query.ShortLinkDTO, 0, len(shortLinks))
		for _, shortLink := range shortLinks {
			dtos = append(dtos, query.ShortLinkDTO{
				Token:       shortLink.Token,
				Destination: shortLink.Destination,
			})
		}
		return dtos
	}
	return toDTOs(), nil
}
