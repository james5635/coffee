// Package storage persists images and other files in SeaweedFS through its
// S3-compatible API.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// Config describes the S3-compatible object storage.
type Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
}

// ConfigFromEnv requires S3_ENDPOINT, AWS_REGION, S3_BUCKET, AWS_ACCESS_KEY_ID
// and AWS_SECRET_ACCESS_KEY; there are no fallback values.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	required := []struct {
		key   string
		value *string
	}{
		{"S3_ENDPOINT", new(string)},
		{"AWS_REGION", new(string)},
		{"S3_BUCKET", new(string)},
		{"AWS_ACCESS_KEY_ID", new(string)},
		{"AWS_SECRET_ACCESS_KEY", new(string)},
	}
	for _, field := range required {
		*field.value = strings.TrimSpace(getenv(field.key))
		if *field.value == "" {
			return Config{}, fmt.Errorf("%s is required", field.key)
		}
	}
	return Config{
		Endpoint:        *required[0].value,
		Region:          *required[1].value,
		Bucket:          *required[2].value,
		AccessKeyID:     *required[3].value,
		SecretAccessKey: *required[4].value,
	}, nil
}

// Store reads and writes objects in one bucket.
type Store struct {
	client   *s3.Client
	bucket   string
	endpoint string
}

// New builds a path-style S3 client pointed at the configured endpoint, as
// required by SeaweedFS.
func New(cfg Config) *Store {
	awsCfg := aws.Config{
		Region:      cfg.Region,
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")),
	}
	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(cfg.Endpoint)
		options.UsePathStyle = true
	})
	return &Store{
		client:   client,
		bucket:   cfg.Bucket,
		endpoint: strings.TrimRight(cfg.Endpoint, "/"),
	}
}

// URL returns the public path-style URL for an object.
func (s *Store) URL(key string) string {
	return fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, strings.TrimLeft(key, "/"))
}

// Put stores an object, replacing any existing object with the same key.
func (s *Store) Put(ctx context.Context, key string, body io.Reader, contentType string) error {
	input := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(strings.TrimLeft(key, "/")),
		Body:   body,
	}
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}
	if _, err := s.client.PutObject(ctx, input); err != nil {
		return fmt.Errorf("put object %q: %w", key, err)
	}
	return nil
}

// Get returns an object's content and content type.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, string, error) {
	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(strings.TrimLeft(key, "/")),
	})
	if err != nil {
		return nil, "", fmt.Errorf("get object %q: %w", key, err)
	}
	return output.Body, aws.ToString(output.ContentType), nil
}

// Delete removes an object. Deleting a missing object is not an error (S3
// semantics).
func (s *Store) Delete(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(strings.TrimLeft(key, "/")),
	}); err != nil {
		return fmt.Errorf("delete object %q: %w", key, err)
	}
	return nil
}

// EnsureBucket creates the bucket when it does not exist yet.
func (s *Store) EnsureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)})
	if err == nil {
		return nil
	}
	var responseErr *smithyhttp.ResponseError
	if errors.As(err, &responseErr) && responseErr.HTTPStatusCode() == http.StatusNotFound {
		if _, createErr := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(s.bucket)}); createErr != nil {
			return fmt.Errorf("create bucket %q: %w", s.bucket, createErr)
		}
		return nil
	}
	return fmt.Errorf("head bucket %q: %w", s.bucket, err)
}
