package repository

import (
	"context"

	"github.com/james5635/coffee/backend/db"
)

var _ AuditRepository = (*Postgres)(nil)

func (p *Postgres) CreateAuditLog(ctx context.Context, params db.CreateAuditLogParams) (db.AuditLog, error) {
	return p.queries.CreateAuditLog(ctx, params)
}

func (p *Postgres) ListAuditLogs(ctx context.Context, filter AuditFilter) ([]db.AuditLog, error) {
	return p.queries.ListAuditLogs(ctx, db.ListAuditLogsParams{
		Entity:     nullStringQ(filter.Entity),
		ActorID:    nullInt64(filter.ActorID),
		FromTs:     nullTimePtr(filter.From),
		ToTs:       nullTimePtr(filter.To),
		PageSize:   filter.PageSize,
		PageOffset: filter.PageOffset,
	})
}
