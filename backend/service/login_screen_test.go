package service

import (
	"bytes"
	"context"
		"errors"
	"io"
	"testing"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// fakeLoginScreenRepository is an in-memory LoginScreenRepository.
type fakeLoginScreenRepository struct {
	rows       []db.LoginScreenImage
	nextID     int64
	auditCount int
	createErr  error
}

func newFakeLoginScreenRepository() *fakeLoginScreenRepository {
	return &fakeLoginScreenRepository{nextID: 1}
}

func (f *fakeLoginScreenRepository) ListLoginScreenImages(context.Context) ([]db.LoginScreenImage, error) {
	return append([]db.LoginScreenImage(nil), f.rows...), nil
}

func (f *fakeLoginScreenRepository) GetActiveLoginScreenImage(context.Context) (db.LoginScreenImage, error) {
	for _, row := range f.rows {
		if row.IsActive {
			return row, nil
		}
	}
	return db.LoginScreenImage{}, repository.ErrNotFound
}

func (f *fakeLoginScreenRepository) GetLoginScreenImageByID(_ context.Context, id int64) (db.LoginScreenImage, error) {
	for _, row := range f.rows {
		if row.ID == id {
			return row, nil
		}
	}
	return db.LoginScreenImage{}, repository.ErrNotFound
}

func (f *fakeLoginScreenRepository) CreateLoginScreenImageWithAudit(_ context.Context, params db.CreateLoginScreenImageParams, _ db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	if f.createErr != nil {
		return db.LoginScreenImage{}, f.createErr
	}
	row := db.LoginScreenImage{
		ID:        f.nextID,
		ImageUrl:  params.ImageUrl,
		AltText:   params.AltText,
		IsActive:  params.IsActive,
		CreatedBy: params.CreatedBy,
	}
	f.nextID++
	f.rows = append(f.rows, row)
	f.auditCount++
	return row, nil
}

func (f *fakeLoginScreenRepository) SetActiveLoginScreenImageWithAudit(_ context.Context, id int64, _ db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	for i, row := range f.rows {
		if row.ID == id {
			for j := range f.rows {
				f.rows[j].IsActive = j == i
			}
			f.auditCount++
			return f.rows[i], nil
		}
	}
	return db.LoginScreenImage{}, repository.ErrNotFound
}

func (f *fakeLoginScreenRepository) DeleteLoginScreenImageWithAudit(_ context.Context, id int64, _ db.CreateAuditLogParams) (db.LoginScreenImage, error) {
	for i, row := range f.rows {
		if row.ID == id {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			f.auditCount++
			return row, nil
		}
	}
	return db.LoginScreenImage{}, repository.ErrNotFound
}

// fakeLoginScreenMedia records uploads and deletions.
type fakeLoginScreenMedia struct {
	uploaded []string
	deleted  []string
}

func (f *fakeLoginScreenMedia) UploadLoginScreenImage(_ context.Context, _ int64, _ io.Reader) (string, error) {
	path := "/login-screen/uploaded.png"
	f.uploaded = append(f.uploaded, path)
	return path, nil
}

func (f *fakeLoginScreenMedia) DeleteObject(_ context.Context, publicPath string) error {
	f.deleted = append(f.deleted, publicPath)
	return nil
}

func loginScreenAdminCtx() context.Context {
	return ctxWithPrincipal(principal(9, []string{"admin"}, []string{"login_screen.manage"}))
}

// Covers BR-MEDIA-05: the active image is readable anonymously; management
// operations require login_screen.manage.
func TestLoginScreenActiveImageIsPublicButManagementRequiresPermission(t *testing.T) {
	repo := newFakeLoginScreenRepository()
	media := &fakeLoginScreenMedia{}
	svc := NewLoginScreenService(repo, media)

	// Anonymous read of the active image (no principal in context).
	if _, err := svc.Upload(loginScreenAdminCtx(), int64(len(pngBytes)), bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("seed upload: %v", err)
	}
	if _, err := svc.ActiveImage(context.Background()); err != nil {
		t.Fatalf("anonymous ActiveImage: %v", err)
	}
	// Anonymous and non-admin callers are rejected for management reads.
	if _, err := svc.List(context.Background()); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("anonymous List: expected ErrUnauthenticated, got %v", err)
	}
	cashier := ctxWithPrincipal(principal(3, []string{"cashier"}, []string{"payment.accept"}))
	if _, err := svc.List(cashier); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier List: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.SetActive(cashier, 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier SetActive: expected ErrForbidden, got %v", err)
	}
	if err := svc.Delete(cashier, 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("cashier Delete: expected ErrForbidden, got %v", err)
	}
}

// Covers BR-MEDIA-05: the first upload becomes active; later uploads do not
// steal the active flag, and every mutation is audited.
func TestLoginScreenFirstUploadBecomesActiveAndMutationsAreAudited(t *testing.T) {
	repo := newFakeLoginScreenRepository()
	svc := NewLoginScreenService(repo, &fakeLoginScreenMedia{})

	first, err := svc.Upload(loginScreenAdminCtx(), int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("first upload: %v", err)
	}
	if !first.IsActive {
		t.Errorf("first upload should be active")
	}
	second, err := svc.Upload(loginScreenAdminCtx(), int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("second upload: %v", err)
	}
	if second.IsActive {
		t.Errorf("second upload should not steal the active flag")
	}
	if repo.auditCount != 2 {
		t.Errorf("auditCount = %d, want 2 (one per upload)", repo.auditCount)
	}

	if _, err := svc.SetActive(loginScreenAdminCtx(), second.ID); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	active, err := svc.ActiveImage(context.Background())
	if err != nil || active.ID != second.ID {
		t.Errorf("active after SetActive = %+v, %v; want id %d", active, err, second.ID)
	}
}

// Covers BR-MEDIA-05: deleting the active image leaves no active image and
// removes the stored object after the row commits.
func TestLoginScreenDeleteRemovesObjectAndLeavesNoActiveImage(t *testing.T) {
	repo := newFakeLoginScreenRepository()
	media := &fakeLoginScreenMedia{}
	svc := NewLoginScreenService(repo, media)

	created, err := svc.Upload(loginScreenAdminCtx(), int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if err := svc.Delete(loginScreenAdminCtx(), created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.ActiveImage(context.Background()); !errors.Is(err, ErrNotFound) {
		t.Errorf("ActiveImage after delete: expected ErrNotFound, got %v", err)
	}
	if len(media.deleted) != 1 || media.deleted[0] != "/login-screen/uploaded.png" {
		t.Errorf("deleted = %v, want the uploaded object removed", media.deleted)
	}
	if err := svc.Delete(loginScreenAdminCtx(), 9999); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete missing: expected ErrNotFound, got %v", err)
	}
}

// Covers BR-MEDIA-05: an upload whose row insert fails deletes the stored
// object so no orphan remains.
func TestLoginScreenUploadDeletesObjectWhenInsertFails(t *testing.T) {
	repo := newFakeLoginScreenRepository()
	repo.createErr = errors.New("db down")
	media := &fakeLoginScreenMedia{}
	svc := NewLoginScreenService(repo, media)

	if _, err := svc.Upload(loginScreenAdminCtx(), int64(len(pngBytes)), bytes.NewReader(pngBytes)); err == nil {
		t.Fatal("expected error when insert fails")
	}
	if len(media.deleted) != 1 {
		t.Errorf("deleted = %v, want the orphan object removed", media.deleted)
	}
}

