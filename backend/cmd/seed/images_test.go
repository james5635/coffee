package main

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/james5635/coffee/backend/db"
)

type fakeMediaService struct {
	names       []string
	content     map[string]string
	contentType map[string]string
}

func (f *fakeMediaService) Put(_ context.Context, key string, body io.Reader, contentType string) error {
	data, _ := io.ReadAll(body)
	name := strings.TrimPrefix(key, "products/")
	f.names = append(f.names, name)
	if f.content == nil {
		f.content = make(map[string]string)
		f.contentType = make(map[string]string)
	}
	f.content[name] = string(data)
	f.contentType[name] = contentType
	return nil
}

func TestImageFilesSkipsNonImages(t *testing.T) {
	files, err := imageFiles()
	if err != nil {
		t.Fatalf("imageFiles: %v", err)
	}
	if len(files) != len(productImages)+len(loginScreenImages) {
		t.Fatalf("files = %v, want %d images", files, len(productImages)+len(loginScreenImages))
	}
	for _, name := range files {
		if strings.HasSuffix(name, ".md") {
			t.Errorf("non-image %q was listed", name)
		}
		if imageContentType(name) == "" {
			t.Errorf("image %q has no content type", name)
		}
	}
}

func TestSyncImagesUploadsAllImages(t *testing.T) {
	media := &fakeMediaService{}
	if err := syncImages(context.Background(), media); err != nil {
		t.Fatalf("syncImages: %v", err)
	}
	if len(media.names) != len(productImages) {
		t.Fatalf("uploaded %d images, want %d", len(media.names), len(productImages))
	}
	for _, name := range media.names {
		if len(media.content[name]) == 0 {
			t.Errorf("image %q is empty", name)
		}
		if !strings.HasPrefix(media.contentType[name], "image/") {
			t.Errorf("image %q content type = %q", name, media.contentType[name])
		}
	}
}

type fakeLoginScreenUploader struct {
	uploads []int64
}

func (f *fakeLoginScreenUploader) Upload(_ context.Context, size int64, _ io.Reader) (db.LoginScreenImage, error) {
	f.uploads = append(f.uploads, size)
	return db.LoginScreenImage{ID: int64(len(f.uploads)), ImageUrl: "/login-screen/x.jpeg"}, nil
}

func TestSyncLoginScreenImagesUploadsAll(t *testing.T) {
	uploader := &fakeLoginScreenUploader{}
	if err := syncLoginScreenImages(context.Background(), uploader, loginScreenImages); err != nil {
		t.Fatalf("syncLoginScreenImages: %v", err)
	}
	if len(uploader.uploads) != len(loginScreenImages) {
		t.Fatalf("uploaded %d images, want %d", len(uploader.uploads), len(loginScreenImages))
	}
	for _, size := range uploader.uploads {
		if size <= 0 {
			t.Errorf("upload size = %d, want > 0", size)
		}
	}
}

func TestSyncImagesWithoutMediaServiceIsNoop(t *testing.T) {
	if err := syncImages(context.Background(), nil); err != nil {
		t.Fatalf("syncImages(nil): %v", err)
	}
}
