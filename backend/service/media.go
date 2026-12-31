package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// MaxProductImageSize is the upload limit for product media (BR-MEDIA-02).
const MaxProductImageSize = 5 << 20 // 5 MiB

// allowedImageTypes is the content-type allowlist. The type is derived from the
// bytes, never from the filename (BR-MEDIA-02).
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// MediaService stores product media in object storage.
type MediaService interface {
	EnsureBucket(ctx context.Context) error
	// UploadProductImage validates an image and stores it under a
	// server-generated key. It returns the public API path for the image.
	UploadProductImage(ctx context.Context, size int64, body io.Reader) (string, error)
	// UploadLoginScreenImage validates an image and stores it under the
	// login-screen/ prefix. It returns the public API path for the image.
	UploadLoginScreenImage(ctx context.Context, size int64, body io.Reader) (string, error)
	// DeleteObject removes a stored object (used when replacing an image,
	// BR-MEDIA-04).
	DeleteObject(ctx context.Context, publicPath string) error
}

// ObjectStore is the object-storage surface used by the media service.
type ObjectStore interface {
	EnsureBucket(ctx context.Context) error
	Put(ctx context.Context, key string, body io.Reader, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, string, error)
	Delete(ctx context.Context, key string) error
}

type mediaService struct {
	store ObjectStore
}

func NewMediaService(store ObjectStore) MediaService {
	return &mediaService{store: store}
}

func (s *mediaService) EnsureBucket(ctx context.Context) error {
	return s.store.EnsureBucket(ctx)
}

// UploadProductImage stores an image under the products/ prefix. Only staff
// with product.manage may upload.
func (s *mediaService) UploadProductImage(ctx context.Context, size int64, body io.Reader) (string, error) {
	return s.storeImage(ctx, "product.manage", "products", size, body)
}

// UploadLoginScreenImage stores a login-screen backdrop under the
// login-screen/ prefix. Only callers with login_screen.manage may upload
// (BR-MEDIA-05).
func (s *mediaService) UploadLoginScreenImage(ctx context.Context, size int64, body io.Reader) (string, error) {
	return s.storeImage(ctx, "login_screen.manage", "login-screen", size, body)
}

func (s *mediaService) storeImage(ctx context.Context, permission, prefix string, size int64, body io.Reader) (string, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return "", err
	}
	if err := requirePermission(principal, permission); err != nil {
		return "", err
	}
	if size <= 0 || size > MaxProductImageSize {
		return "", fmt.Errorf("%w: image exceeds the upload limit", ErrInvalidInput)
	}
	// Buffer the whole upload (bounded by the size limit) so the stored
	// body is a seekable bytes.Reader: the S3 SDK must seek to the start
	// to compute the payload hash and rejects non-seekable streams.
	content, err := io.ReadAll(io.LimitReader(body, MaxProductImageSize+1))
	if err != nil {
		return "", fmt.Errorf("%w: cannot read image", ErrInvalidInput)
	}
	if int64(len(content)) > MaxProductImageSize {
		return "", fmt.Errorf("%w: image exceeds the upload limit", ErrInvalidInput)
	}
	head := content
	if len(head) > 512 {
		head = head[:512]
	}
	contentType := http.DetectContentType(head)
	extension, allowed := allowedImageTypes[contentType]
	if !allowed {
		return "", fmt.Errorf("%w: unsupported image type %q", ErrInvalidInput, contentType)
	}
	suffix := make([]byte, 16)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("generate media key: %w", err)
	}
	name := hex.EncodeToString(suffix) + extension
	key := prefix + "/" + name
	if err := s.store.Put(ctx, key, bytes.NewReader(content), contentType); err != nil {
		return "", err
	}
	return "/" + key, nil
}

func (s *mediaService) DeleteObject(ctx context.Context, publicPath string) error {
	key := strings.TrimPrefix(strings.TrimSpace(publicPath), "/")
	if (!strings.HasPrefix(key, "products/") && !strings.HasPrefix(key, "login-screen/")) || strings.Contains(key, "..") {
		return nil
	}
	return s.store.Delete(ctx, key)
}
