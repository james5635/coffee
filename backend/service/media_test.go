package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

// fakeObjectStore records objects written through the media service.
type fakeObjectStore struct {
	bucketEnsured bool
	objects       map[string][]byte
	contentTypes  map[string]string
	deleted       []string
}

func newFakeObjectStore() *fakeObjectStore {
	return &fakeObjectStore{objects: map[string][]byte{}, contentTypes: map[string]string{}}
}

func (f *fakeObjectStore) EnsureBucket(ctx context.Context) error {
	f.bucketEnsured = true
	return nil
}

func (f *fakeObjectStore) Put(ctx context.Context, key string, body io.Reader, contentType string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	f.objects[key] = data
	f.contentTypes[key] = contentType
	return nil
}

func (f *fakeObjectStore) Get(ctx context.Context, key string) (io.ReadCloser, string, error) {
	data, ok := f.objects[key]
	if !ok {
		return nil, "", errors.New("not found")
	}
	return io.NopCloser(bytes.NewReader(data)), f.contentTypes[key], nil
}

func (f *fakeObjectStore) Delete(ctx context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	delete(f.objects, key)
	return nil
}

var (
	pngBytes  = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("x"), 64)...)
	jpegBytes = append([]byte("\xff\xd8\xff\xe0"), bytes.Repeat([]byte("x"), 64)...)
)

func mediaUploadContext(role string, permissions ...string) context.Context {
	return ctxWithPrincipal(principal(5, []string{role}, permissions))
}

func TestMediaUploadRequiresProductManage(t *testing.T) {
	store := newFakeObjectStore()
	svc := NewMediaService(store)
	customer := mediaUploadContext("customer")
	if _, err := svc.UploadProductImage(customer, int64(len(pngBytes)), bytes.NewReader(pngBytes)); !errors.Is(err, ErrForbidden) {
		t.Errorf("customer: expected ErrForbidden, got %v", err)
	}
	admin := mediaUploadContext("admin", "product.manage")
	if _, err := svc.UploadProductImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes)); err != nil {
		t.Errorf("admin: unexpected error %v", err)
	}
}

func TestMediaUploadValidatesContent(t *testing.T) {
	svc := NewMediaService(newFakeObjectStore())
	admin := mediaUploadContext("admin", "product.manage")

	if _, err := svc.UploadProductImage(admin, 12, strings.NewReader("not an image")); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("text: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.UploadProductImage(admin, MaxProductImageSize+1, bytes.NewReader(pngBytes)); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("oversized: expected ErrInvalidInput, got %v", err)
	}
	if _, err := svc.UploadProductImage(admin, 0, bytes.NewReader(pngBytes)); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("empty: expected ErrInvalidInput, got %v", err)
	}
}

func TestMediaUploadDerivesTypeFromContentAndGeneratesKey(t *testing.T) {
	store := newFakeObjectStore()
	svc := NewMediaService(store)
	admin := mediaUploadContext("admin", "product.manage")

	path, err := svc.UploadProductImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("UploadProductImage: %v", err)
	}
	if !strings.HasPrefix(path, "/products/") || !strings.HasSuffix(path, ".png") {
		t.Errorf("path = %q, want /products/<generated>.png", path)
	}
	key := strings.TrimPrefix(path, "/")
	if store.contentTypes[key] != "image/png" {
		t.Errorf("content type = %q, want image/png", store.contentTypes[key])
	}
	if strings.Contains(path, "..") {
		t.Errorf("path = %q is not sanitized", path)
	}
	// A second upload of identical bytes gets a different server-generated key.
	second, err := svc.UploadProductImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("second upload: %v", err)
	}
	if second == path {
		t.Errorf("server-generated keys collide: %q", second)
	}

	jpegPath, err := svc.UploadProductImage(admin, int64(len(jpegBytes)), bytes.NewReader(jpegBytes))
	if err != nil {
		t.Fatalf("jpeg upload: %v", err)
	}
	if !strings.HasSuffix(jpegPath, ".jpg") {
		t.Errorf("jpeg path = %q, want .jpg", jpegPath)
	}
}

// Covers BR-MEDIA-05: login-screen uploads require login_screen.manage,
// validate content like product images, and get server-generated keys under
// the login-screen/ prefix.
func TestMediaUploadLoginScreenImage(t *testing.T) {
	store := newFakeObjectStore()
	svc := NewMediaService(store)
	admin := mediaUploadContext("admin", "login_screen.manage")

	if _, err := svc.UploadLoginScreenImage(mediaUploadContext("admin", "product.manage"), int64(len(pngBytes)), bytes.NewReader(pngBytes)); !errors.Is(err, ErrForbidden) {
		t.Errorf("product.manage only: expected ErrForbidden, got %v", err)
	}
	if _, err := svc.UploadLoginScreenImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("UploadLoginScreenImage: %v", err)
	}
	path, err := svc.UploadLoginScreenImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("second UploadLoginScreenImage: %v", err)
	}
	if !strings.HasPrefix(path, "/login-screen/") || !strings.HasSuffix(path, ".png") {
		t.Errorf("path = %q, want /login-screen/<generated>.png", path)
	}
	if err := svc.DeleteObject(admin, path); err != nil {
		t.Fatalf("DeleteObject(login-screen): %v", err)
	}
	if len(store.deleted) != 1 {
		t.Errorf("deleted = %v, want the login-screen object removed", store.deleted)
	}
}

func TestMediaDeleteRemovesOnlyProductObjects(t *testing.T) {
	store := newFakeObjectStore()
	svc := NewMediaService(store)
	admin := mediaUploadContext("admin", "product.manage")
	path, err := svc.UploadProductImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("UploadProductImage: %v", err)
	}
	if err := svc.DeleteObject(admin, path); err != nil {
		t.Fatalf("DeleteObject: %v", err)
	}
	if len(store.deleted) != 1 || store.deleted[0] != strings.TrimPrefix(path, "/") {
		t.Errorf("deleted = %v, want the uploaded key", store.deleted)
	}
	// Paths outside products/ are ignored.
	if err := svc.DeleteObject(admin, "/etc/passwd"); err != nil {
		t.Fatalf("DeleteObject(outside): %v", err)
	}
	if len(store.deleted) != 1 {
		t.Errorf("deleted = %v, want no additional deletion", store.deleted)
	}
}

// seekableStore mimics the S3 SDK: Put seeks the body to the start before
// reading (to compute the payload hash) and rejects non-seekable streams.
type seekableStore struct{ *fakeObjectStore }

func (s seekableStore) Put(ctx context.Context, key string, body io.Reader, contentType string) error {
	seeker, ok := body.(io.Seeker)
	if !ok {
		return errors.New("request stream is not seekable")
	}
	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		return err
	}
	return s.fakeObjectStore.Put(ctx, key, body, contentType)
}

// Covers BR-MEDIA-05: login-screen uploads must reach storage with a
// seekable body, or the S3 PutObject fails to hash the payload.
func TestMediaUploadLoginScreenImageUsesSeekableBody(t *testing.T) {
	store := seekableStore{newFakeObjectStore()}
	svc := NewMediaService(store)
	admin := mediaUploadContext("admin", "login_screen.manage")

	path, err := svc.UploadLoginScreenImage(admin, int64(len(pngBytes)), bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("UploadLoginScreenImage: %v", err)
	}
	if !strings.HasPrefix(path, "/login-screen/") {
		t.Errorf("path = %q, want the login-screen/ prefix", path)
	}
}
