package service

import (
	"context"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// AuditService exposes the append-only audit log to administrators.
type AuditService interface {
	List(ctx context.Context, filter repository.AuditFilter) ([]db.AuditLog, error)
}

type auditService struct {
	repository repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditService{repository: repo}
}

// List returns audit entries. Admin only (BR-AUD-02).
func (s *auditService) List(ctx context.Context, filter repository.AuditFilter) ([]db.AuditLog, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, "audit.read"); err != nil {
		return nil, err
	}
	filter.PageSize, filter.PageOffset = clampPage(filter.PageSize, filter.PageOffset)
	return s.repository.ListAuditLogs(ctx, filter)
}
