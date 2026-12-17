package service

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/james5635/coffee/backend/storage"
)

// MediaService stores product media in object storage.
type MediaService interface {
	EnsureBucket(ctx context.Context) error
	UploadProductImage(ctx context.Context, name string, body io.Reader, contentType string) error
}

type mediaService struct {
	store *storage.Store
}

func NewMediaService(store *storage.Store) MediaService {
	return &mediaService{store: store}
}

func (s *mediaService) EnsureBucket(ctx context.Context) error {
	return s.store.EnsureBucket(ctx)
}

// UploadProductImage stores an image under the products/ prefix. Only staff
// with menu.manage may upload.
func (s *mediaService) UploadProductImage(ctx context.Context, name string, body io.Reader, contentType string) error {
	principal, err := principalFor(ctx)
	if err != nil {
		return err
	}
	if err := requirePermission(principal, "menu.manage"); err != nil {
		return err
	}
	name = strings.TrimPrefix(strings.TrimSpace(name), "/")
	if name == "" || strings.Contains(name, "..") || !strings.HasPrefix(contentType, "image/") {
		return fmt.Errorf("%w: invalid media", ErrInvalidInput)
	}
	return s.store.Put(ctx, "products/"+name, body, contentType)
}
