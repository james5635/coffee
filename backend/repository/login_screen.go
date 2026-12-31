package repository

import (
	"context"
	"database/sql"

	"github.com/james5635/coffee/backend/db"
)

var _ LoginScreenRepository = (*Postgres)(nil)

func (p *Postgres) ListLoginScreenImages(ctx context.Context) ([]db.LoginScreenImage, error) {
	return p.queries.ListLoginScreenImages(ctx)
}

func (p *Postgres) GetActiveLoginScreenImage(ctx context.Context) (db.LoginScreenImage, error) {
	row, err := p.queries.GetActiveLoginScreenImage(ctx)
	if err != nil {
		return db.LoginScreenImage{}, mapQueryError(err)
	}
	return row, nil
}

func (p *Postgres) GetLoginScreenImageByID(ctx context.Context, id int64) (db.LoginScreenImage, error) {
	row, err := p.queries.GetLoginScreenImageByID(ctx, id)
	if err != nil {
		return db.LoginScreenImage{}, mapQueryError(err)
	}
	return row, nil
}

// CreateLoginScreenImageWithAudit inserts the image and its audit entry in
// one transaction (BR-AUD-01).
func (p *Postgres) CreateLoginScreenImageWithAudit(ctx context.Context, params db.CreateLoginScreenImageParams, audit db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	var image db.LoginScreenImage
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		image, err = q.CreateLoginScreenImage(ctx, params)
		if err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: image.ID, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return image, err
}

// SetActiveLoginScreenImageWithAudit activates one image and audits the
// change in one transaction (BR-AUD-01).
func (p *Postgres) SetActiveLoginScreenImageWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	var image db.LoginScreenImage
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		image, err = q.SetActiveLoginScreenImage(ctx, id)
		if err != nil {
			return mapQueryError(err)
		}
		audit.EntityID = sql.NullInt64{Int64: id, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return image, err
}

// DeleteLoginScreenImageWithAudit deletes the image and writes its audit
// entry in one transaction (BR-AUD-01), returning the deleted row so the
// caller can remove the stored object afterwards.
func (p *Postgres) DeleteLoginScreenImageWithAudit(ctx context.Context, id int64, audit db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	var deleted db.LoginScreenImage
	err := p.inTx(ctx, func(q *db.Queries) error {
		var err error
		deleted, err = q.GetLoginScreenImageByID(ctx, id)
		if err != nil {
			return mapQueryError(err)
		}
		if _, err := q.DeleteLoginScreenImage(ctx, id); err != nil {
			return err
		}
		audit.EntityID = sql.NullInt64{Int64: id, Valid: true}
		_, err = q.CreateAuditLog(ctx, audit)
		return err
	})
	return deleted, err
}
