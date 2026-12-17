package main

import (
	"context"
	"io"
	"strings"
	"testing"
)

type fakeObjectStore struct {
	keys    []string
	content map[string]string
}

func (f *fakeObjectStore) Put(_ context.Context, key string, body io.Reader, _ string) error {
	data, _ := io.ReadAll(body)
	f.keys = append(f.keys, key)
	if f.content == nil {
		f.content = make(map[string]string)
	}
	f.content[key] = string(data)
	return nil
}

func (f *fakeObjectStore) Delete(_ context.Context, key string) error {
	f.keys = append(f.keys, key)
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

func TestSyncImagesUploadsUnderProductsPrefix(t *testing.T) {
	store := &fakeObjectStore{}
	if err := syncImages(context.Background(), store); err != nil {
		t.Fatalf("syncImages: %v", err)
	}
	if len(store.keys) != len(productImages) {
		t.Fatalf("uploaded %d objects, want %d", len(store.keys), len(productImages))
	}
	for _, key := range store.keys {
		if !strings.HasPrefix(key, "products/") {
			t.Errorf("key %q is not under products/", key)
		}
		if len(store.content[key]) == 0 {
			t.Errorf("object %q is empty", key)
		}
	}
}

func TestSyncImagesWithoutStoreIsNoop(t *testing.T) {
	if err := syncImages(context.Background(), nil); err != nil {
		t.Fatalf("syncImages(nil): %v", err)
	}
}
