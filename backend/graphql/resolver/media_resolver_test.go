package resolver

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/service"
)

// fakeMedia records media operations in call order.
type fakeMedia struct {
	service.MediaService
	events    *[]string
	uploadErr error
}

func (f *fakeMedia) UploadProductImage(ctx context.Context, size int64, body io.Reader) (string, error) {
	*f.events = append(*f.events, "upload")
	if f.uploadErr != nil {
		return "", f.uploadErr
	}
	return "/products/new.png", nil
}

func (f *fakeMedia) DeleteObject(ctx context.Context, path string) error {
	*f.events = append(*f.events, "delete:"+path)
	return nil
}

// fakeMenu records catalog operations in call order.
type fakeMenu struct {
	service.MenuService
	events  *[]string
	product db.Product
	setErr  error
}

func (f *fakeMenu) ProductByID(ctx context.Context, id int64) (db.Product, error) {
	return f.product, nil
}

func (f *fakeMenu) SetProductImage(ctx context.Context, id int64, imageURL string) error {
	*f.events = append(*f.events, "set:"+imageURL)
	return f.setErr
}

func (f *fakeMenu) Product(ctx context.Context, id int64) (service.ProductView, error) {
	return service.ProductView{Product: db.Product{ID: id, Name: "Espresso", ImageUrl: "/products/new.png"}}, nil
}

func uploadInput() graphql.Upload {
	return graphql.Upload{File: strings.NewReader("image-bytes"), Size: 11}
}

// Covers BR-MEDIA-04: the old object is deleted only after the update commits.
func TestImageReplacementDeletesTheOldObjectAfterTheUpdate(t *testing.T) {
	events := []string{}
	r := &mutationResolver{&Resolver{
		Media: &fakeMedia{events: &events},
		Menu:  &fakeMenu{events: &events, product: db.Product{ID: 1, ImageUrl: "/products/old.png"}},
	}}
	if _, err := r.UploadProductImage(context.Background(), graphID(1), uploadInput()); err != nil {
		t.Fatalf("UploadProductImage: %v", err)
	}
	want := []string{"upload", "set:/products/new.png", "delete:/products/old.png"}
	if strings.Join(events, ",") != strings.Join(want, ",") {
		t.Errorf("events = %v, want %v (old object deleted only after the update)", events, want)
	}
}

// Covers BR-MEDIA-04: a failed update keeps the old object and cleans the new one.
func TestFailedImageUpdateKeepsTheOldObject(t *testing.T) {
	events := []string{}
	r := &mutationResolver{&Resolver{
		Media: &fakeMedia{events: &events},
		Menu:  &fakeMenu{events: &events, product: db.Product{ID: 1, ImageUrl: "/products/old.png"}, setErr: errors.New("db down")},
	}}
	if _, err := r.UploadProductImage(context.Background(), graphID(1), uploadInput()); err == nil {
		t.Fatal("expected the update failure to surface")
	}
	want := []string{"upload", "set:/products/new.png", "delete:/products/new.png"}
	if strings.Join(events, ",") != strings.Join(want, ",") {
		t.Errorf("events = %v, want %v (new object cleaned up, old kept)", events, want)
	}
}
