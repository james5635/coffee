package service

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

// loginScreenManagePermission gates every login-screen management operation;
// only the admin role is granted it (BR-MEDIA-05).
const loginScreenManagePermission = "login_screen.manage"

// LoginScreenService manages the full-screen photo behind the sign-in panel.
// The active image is public (anonymous read); all management requires
// login_screen.manage and is audited in the same transaction (BR-AUD-01).
type LoginScreenService interface {
	// ActiveImage returns the single active image for anonymous display.
	// It returns ErrNotFound when no image is active.
	ActiveImage(ctx context.Context) (db.LoginScreenImage, error)
	List(ctx context.Context) ([]db.LoginScreenImage, error)
	// Upload stores an image in object storage and records it. The first
	// upload becomes active automatically.
	Upload(ctx context.Context, size int64, body io.Reader) (db.LoginScreenImage, error)
	// SetActive makes one image the active backdrop, deactivating all others.
	SetActive(ctx context.Context, id int64) (db.LoginScreenImage, error)
	// Delete removes an image record and, after the commit, its stored object.
	Delete(ctx context.Context, id int64) error
}

type loginScreenService struct {
	repository repository.LoginScreenRepository
	media      LoginScreenMedia
}

// LoginScreenMedia is the object-storage surface used for login-screen
// images: uploads go under the login-screen/ prefix.
type LoginScreenMedia interface {
	UploadLoginScreenImage(ctx context.Context, size int64, body io.Reader) (string, error)
	DeleteObject(ctx context.Context, publicPath string) error
}

func NewLoginScreenService(repo repository.LoginScreenRepository, media LoginScreenMedia) LoginScreenService {
	return &loginScreenService{repository: repo, media: media}
}

func (s *loginScreenService) ActiveImage(ctx context.Context) (db.LoginScreenImage, error) {
	image, err := s.repository.GetActiveLoginScreenImage(ctx)
	if err != nil {
		return db.LoginScreenImage{}, translateNotFound(err)
	}
	return image, nil
}

// translateNotFound converts the repository's not-found sentinel into the
// service-level one callers (and the resolver) recognize.
func translateNotFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *loginScreenService) List(ctx context.Context) ([]db.LoginScreenImage, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	if err := requirePermission(principal, loginScreenManagePermission); err != nil {
		return nil, err
	}
	return s.repository.ListLoginScreenImages(ctx)
}

func (s *loginScreenService) Upload(ctx context.Context, size int64, body io.Reader) (db.LoginScreenImage, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.LoginScreenImage{}, err
	}
	if err := requirePermission(principal, loginScreenManagePermission); err != nil {
		return db.LoginScreenImage{}, err
	}
	if s.media == nil {
		return db.LoginScreenImage{}, fmt.Errorf("%w: media storage is not configured", ErrInvalidState)
	}
	// The first image becomes active; later uploads wait for an explicit
	// set-active so the current backdrop never changes unexpectedly.
	_, activeErr := s.repository.GetActiveLoginScreenImage(ctx)
	if activeErr != nil && !errors.Is(activeErr, repository.ErrNotFound) {
		return db.LoginScreenImage{}, fmt.Errorf("check active login-screen image: %w", activeErr)
	}
	publicPath, err := s.media.UploadLoginScreenImage(ctx, size, body)
	if err != nil {
		return db.LoginScreenImage{}, err
	}
	image, err := s.repository.CreateLoginScreenImageWithAudit(ctx, db.CreateLoginScreenImageParams{
		ImageUrl: publicPath, AltText: "", IsActive: activeErr != nil, CreatedBy: auditActorID(principal.UserID),
	}, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "create", Entity: "login_screen_image",
		BeforeSummary: "", AfterSummary: publicPath,
	})
	if err != nil {
		// The row never committed: remove the orphaned object.
		_ = s.media.DeleteObject(ctx, publicPath)
		return db.LoginScreenImage{}, fmt.Errorf("record login-screen image: %w", err)
	}
	return image, nil
}

func (s *loginScreenService) SetActive(ctx context.Context, id int64) (db.LoginScreenImage, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.LoginScreenImage{}, err
	}
	if err := requirePermission(principal, loginScreenManagePermission); err != nil {
		return db.LoginScreenImage{}, err
	}
	current, err := s.repository.GetLoginScreenImageByID(ctx, id)
	if err != nil {
		return db.LoginScreenImage{}, translateNotFound(err)
	}
	image, err := s.repository.SetActiveLoginScreenImageWithAudit(ctx, id, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "activate", Entity: "login_screen_image",
		BeforeSummary: fmt.Sprintf("active=%v", current.IsActive), AfterSummary: "active=true",
	})
	if err != nil {
		return db.LoginScreenImage{}, translateNotFound(err)
	}
	return image, nil
}

func (s *loginScreenService) Delete(ctx context.Context, id int64) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if err := requirePermission(principal, loginScreenManagePermission); err != nil {
		return err
	}
	current, err := s.repository.GetLoginScreenImageByID(ctx, id)
	if err != nil {
		return translateNotFound(err)
	}
	deleted, err := s.repository.DeleteLoginScreenImageWithAudit(ctx, id, db.CreateAuditLogParams{
		ActorID: auditActorID(principal.UserID), Action: "delete", Entity: "login_screen_image",
		BeforeSummary: current.ImageUrl, AfterSummary: "",
	})
	if err != nil {
		return translateNotFound(err)
	}
	// The row committed: remove the stored object (BR-MEDIA-04 pattern).
	_ = s.media.DeleteObject(ctx, deleted.ImageUrl)
	return nil
}
