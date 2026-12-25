package utils

import "context"

type sourceIPKey struct{}

// WithSourceIP attaches the request's client IP to the context for use by
// services that need to key behavior (e.g. login throttling) by source.
func WithSourceIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, sourceIPKey{}, ip)
}

// SourceIPFromContext returns the client IP set by the HTTP layer, or an empty
// string when called outside an HTTP request.
func SourceIPFromContext(ctx context.Context) string {
	ip, _ := ctx.Value(sourceIPKey{}).(string)
	return ip
}
