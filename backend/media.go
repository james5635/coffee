package main

import (
	"context"
	"errors"
	"io"
	"path"
	"strings"

	"github.com/aws/smithy-go"
	"github.com/gin-gonic/gin"
)

// objectStore is the subset of storage.Store used to serve media.
type objectStore interface {
	Get(ctx context.Context, key string) (io.ReadCloser, string, error)
}

// mediaHandler serves public media from object storage at /<prefix>/*path.
// Objects are stored under the given prefix (products/, login-screen/).
func mediaHandler(store objectStore, prefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.Param("path")
		for _, segment := range strings.Split(raw, "/") {
			if segment == ".." {
				c.Status(400)
				return
			}
		}
		key := strings.TrimPrefix(path.Clean(raw), "/")
		if key == "." || key == "" {
			c.Status(404)
			return
		}
		if store == nil {
			c.Status(503)
			return
		}
		body, contentType, err := store.Get(c.Request.Context(), prefix+key)
		if err != nil {
			if isObjectNotFound(err) {
				c.Status(404)
				return
			}
			c.Status(502)
			return
		}
		defer body.Close()
		if contentType != "" {
			c.Header("Content-Type", contentType)
		}
		c.Status(200)
		_, _ = io.Copy(c.Writer, body)
	}
}

// isObjectNotFound reports whether an S3 error means the object is missing.
func isObjectNotFound(err error) bool {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		return code == "NoSuchKey" || code == "NotFound" || code == "NoSuchBucket"
	}
	return false
}
