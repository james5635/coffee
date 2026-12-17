package main

import (
	"context"
	"io"
	"strings"
	"testing"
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
	if len(files) != len(productImages) {
		t.Fatalf("files = %v, want %d images", files, len(productImages))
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

func TestSyncImagesWithoutMediaServiceIsNoop(t *testing.T) {
	if err := syncImages(context.Background(), nil); err != nil {
		t.Fatalf("syncImages(nil): %v", err)
	}
}
