package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/smithy-go"
	"github.com/gin-gonic/gin"
)

type fakeObjectStore struct {
	key         string
	body        io.ReadCloser
	contentType string
	err         error
}

func (f *fakeObjectStore) Get(_ context.Context, key string) (io.ReadCloser, string, error) {
	f.key = key
	return f.body, f.contentType, f.err
}

func mediaRequest(t *testing.T, store objectStore, target string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/products/*path", mediaHandler(store, "products/"))
	router.GET("/login-screen/*path", mediaHandler(store, "login-screen/"))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestMediaHandlerServesObject(t *testing.T) {
	store := &fakeObjectStore{
		body:        io.NopCloser(strings.NewReader("image-bytes")),
		contentType: "image/png",
	}
	recorder := mediaRequest(t, store, "/products/latte.png")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if store.key != "products/latte.png" {
		t.Errorf("key = %q, want products/latte.png", store.key)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("content type = %q, want image/png", got)
	}
	if got := recorder.Body.String(); got != "image-bytes" {
		t.Errorf("body = %q, want image-bytes", got)
	}
}

func TestMediaHandlerNestedKey(t *testing.T) {
	store := &fakeObjectStore{body: io.NopCloser(strings.NewReader("x"))}
	mediaRequest(t, store, "/products/menu/latte.png")
	if store.key != "products/menu/latte.png" {
		t.Errorf("key = %q, want products/menu/latte.png", store.key)
	}
}

func TestMediaHandlerServesLoginScreenImage(t *testing.T) {
	store := &fakeObjectStore{body: io.NopCloser(strings.NewReader("x"))}
	recorder := mediaRequest(t, store, "/login-screen/hero.png")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if store.key != "login-screen/hero.png" {
		t.Errorf("key = %q, want login-screen/hero.png", store.key)
	}
}

func TestMediaHandlerNotFound(t *testing.T) {
	store := &fakeObjectStore{err: &smithy.GenericAPIError{Code: "NoSuchKey"}}
	recorder := mediaRequest(t, store, "/products/missing.png")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestMediaHandlerStorageFailure(t *testing.T) {
	store := &fakeObjectStore{err: &smithy.GenericAPIError{Code: "InternalError"}}
	recorder := mediaRequest(t, store, "/products/latte.png")
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadGateway)
	}
}

func TestMediaHandlerUnavailableWithoutStore(t *testing.T) {
	recorder := mediaRequest(t, nil, "/products/latte.png")
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestMediaHandlerRejectsTraversal(t *testing.T) {
	store := &fakeObjectStore{body: io.NopCloser(strings.NewReader("x"))}
	recorder := mediaRequest(t, store, "/products/../secret")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if store.key != "" {
		t.Errorf("store was called with key %q", store.key)
	}
}
