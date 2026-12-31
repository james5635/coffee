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

	"github.com/james5635/coffee/backend/db"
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

// loginScreenImages are the bundled backdrop photos for the sign-in screen.
// The first entry becomes active on first seed (BR-MEDIA-05).
var loginScreenImages = []string{
	"rustic_coffee_shop.jpeg",
	"japandi_coffee_shop.jpeg",
	"rainy_night_coffee_shop.jpeg",
	"botanical_coffee_shop.jpeg",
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

// loginScreenUploader is the surface used to seed login-screen images.
type loginScreenUploader interface {
	Upload(ctx context.Context, size int64, body io.Reader) (db.LoginScreenImage, error)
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
	for _, image := range productImages {
		content, err := embeddedImages.ReadFile("images/" + image.file)
		if err != nil {
			return fmt.Errorf("read image %q: %w", image.file, err)
		}
		if err := objects.Put(ctx, "products/"+image.file, bytes.NewReader(content), imageContentType(image.file)); err != nil {
			return fmt.Errorf("upload image %q: %w", image.file, err)
		}
	}
	return nil
}

// syncLoginScreenImages uploads each bundled login-screen photo through
// the login-screen service so rows and audit entries are created; the first
// upload becomes active (BR-MEDIA-05).
func syncLoginScreenImages(ctx context.Context, uploader loginScreenUploader, files []string) error {
	for _, name := range files {
		content, err := embeddedImages.ReadFile("images/" + name)
		if err != nil {
			return fmt.Errorf("read login-screen image %q: %w", name, err)
		}
		if _, err := uploader.Upload(ctx, int64(len(content)), bytes.NewReader(content)); err != nil {
			return fmt.Errorf("seed login-screen image %q: %w", name, err)
		}
	}
	return nil
}
