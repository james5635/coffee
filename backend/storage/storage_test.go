package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestConfigFromEnvDefaults(t *testing.T) {
	cfg, err := ConfigFromEnv(env(map[string]string{
		"AWS_ACCESS_KEY_ID":     "admin",
		"AWS_SECRET_ACCESS_KEY": "secret",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv: %v", err)
	}
	if cfg.Endpoint != "http://127.0.0.1:8333" || cfg.Region != "us-east-1" || cfg.Bucket != "my-bucket" {
		t.Fatalf("defaults = %+v", cfg)
	}
}

func TestConfigFromEnvOverrides(t *testing.T) {
	cfg, err := ConfigFromEnv(env(map[string]string{
		"S3_ENDPOINT":           "http://seaweedfs:8333",
		"AWS_REGION":            "eu-central-1",
		"S3_BUCKET":             "assets",
		"AWS_ACCESS_KEY_ID":     "key",
		"AWS_SECRET_ACCESS_KEY": "secret",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv: %v", err)
	}
	if cfg.Endpoint != "http://seaweedfs:8333" || cfg.Region != "eu-central-1" ||
		cfg.Bucket != "assets" || cfg.AccessKeyID != "key" || cfg.SecretAccessKey != "secret" {
		t.Fatalf("overrides = %+v", cfg)
	}
}

func TestConfigFromEnvRequiresCredentials(t *testing.T) {
	for _, values := range []map[string]string{
		{},
		{"AWS_ACCESS_KEY_ID": "admin"},
		{"AWS_SECRET_ACCESS_KEY": "secret"},
	} {
		if _, err := ConfigFromEnv(env(values)); err == nil {
			t.Errorf("env %v: expected an error", values)
		}
	}
}

func testStore(t *testing.T, handler http.Handler) *Store {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return New(Config{
		Endpoint:        server.URL,
		Region:          "us-east-1",
		Bucket:          "my-bucket",
		AccessKeyID:     "admin",
		SecretAccessKey: "secret",
	})
}

func TestURL(t *testing.T) {
	store := New(Config{Endpoint: "http://localhost:8333/", Bucket: "my-bucket"})
	if got, want := store.URL("/products/latte.png"), "http://localhost:8333/my-bucket/products/latte.png"; got != want {
		t.Fatalf("URL = %q, want %q", got, want)
	}
}

func TestPutUsesPathStyleBucketURL(t *testing.T) {
	var method, path, body, contentType string
	store := testStore(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		contentType = r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.WriteHeader(http.StatusOK)
	}))

	if err := store.Put(context.Background(), "/products/latte.png", strings.NewReader("image-bytes"), "image/png"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if method != http.MethodPut {
		t.Errorf("method = %q, want PUT", method)
	}
	if path != "/my-bucket/products/latte.png" {
		t.Errorf("path = %q, want /my-bucket/products/latte.png", path)
	}
	if body != "image-bytes" {
		t.Errorf("body = %q, want image-bytes", body)
	}
	if contentType != "image/png" {
		t.Errorf("content type = %q, want image/png", contentType)
	}
}

func TestGetReturnsBodyAndContentType(t *testing.T) {
	store := testStore(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/my-bucket/products/latte.png" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("image-bytes"))
	}))

	body, contentType, err := store.Get(context.Background(), "products/latte.png")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer body.Close()
	raw, _ := io.ReadAll(body)
	if string(raw) != "image-bytes" {
		t.Errorf("body = %q, want image-bytes", raw)
	}
	if contentType != "image/png" {
		t.Errorf("content type = %q, want image/png", contentType)
	}
}

func TestEnsureBucketCreatesMissingBucket(t *testing.T) {
	var created bool
	store := testStore(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/my-bucket":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPut && r.URL.Path == "/my-bucket":
			created = true
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	if err := store.EnsureBucket(context.Background()); err != nil {
		t.Fatalf("EnsureBucket: %v", err)
	}
	if !created {
		t.Fatalf("bucket was not created")
	}
}

func TestEnsureBucketKeepsExistingBucket(t *testing.T) {
	store := testStore(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || r.URL.Path != "/my-bucket" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))

	if err := store.EnsureBucket(context.Background()); err != nil {
		t.Fatalf("EnsureBucket: %v", err)
	}
}

func TestDeleteUsesPathStyleBucketURL(t *testing.T) {
	var method, path string
	store := testStore(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))

	if err := store.Delete(context.Background(), "products/latte.png"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if method != http.MethodDelete || path != "/my-bucket/products/latte.png" {
		t.Errorf("request = %s %s, want DELETE /my-bucket/products/latte.png", method, path)
	}
}
