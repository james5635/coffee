package main

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

//go:embed images
var embeddedImages embed.FS

// productImage links a seeded product (by SKU) to its bundled image file.
type productImage struct {
	sku  string
	file string
}

var productImages = []productImage{
	{"DRINK-ESP", "espresso.jpg"},
	{"DRINK-CAP", "cappuccino.jpg"},
	{"DRINK-TEA", "black-tea.jpg"},
	{"FOOD-CRO", "butter-croissant.jpg"},
}

func imageContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	default:
		return ""
	}
}

// imageFiles lists the bundled image files (non-images such as
// ATTRIBUTION.md are skipped).
func imageFiles() ([]string, error) {
	entries, err := fs.ReadDir(embeddedImages, "images")
	if err != nil {
		return nil, fmt.Errorf("read bundled images: %w", err)
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || imageContentType(entry.Name()) == "" {
			continue
		}
		files = append(files, entry.Name())
	}
	return files, nil
}

// objectPutter is the object-storage surface used by the seeder.
type objectPutter interface {
	Put(ctx context.Context, key string, body io.Reader, contentType string) error
}

// syncImages uploads the bundled product images to object storage under
// stable product keys (the seeder is trusted internal tooling).
func syncImages(ctx context.Context, objects objectPutter) error {
	if objects == nil {
		return nil
	}
	files, err := imageFiles()
	if err != nil {
		return err
	}
	for _, name := range files {
		content, err := embeddedImages.ReadFile("images/" + name)
		if err != nil {
			return fmt.Errorf("read image %q: %w", name, err)
		}
		if err := objects.Put(ctx, "products/"+name, bytes.NewReader(content), imageContentType(name)); err != nil {
			return fmt.Errorf("upload image %q: %w", name, err)
		}
	}
	return nil
}
