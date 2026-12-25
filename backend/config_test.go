package main

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveServerConfigRequiresHostAndPort(t *testing.T) {
	for _, values := range []map[string]string{
		nil,
		{"BACKEND_HOST": "0.0.0.0"},
		{"BACKEND_PORT": "9000"},
		{"BACKEND_HOST": "  ", "BACKEND_PORT": "9000"},
	} {
		if _, err := resolveServerConfig("", "", env(values)); err == nil {
			t.Errorf("env %v: expected an error when host/port are missing", values)
		}
	}
}

func TestResolveServerConfigFromEnvironment(t *testing.T) {
	got, err := resolveServerConfig("", "", env(map[string]string{
		"BACKEND_HOST": "0.0.0.0",
		"BACKEND_PORT": "9000",
	}))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "0.0.0.0" || got.Port != 9000 {
		t.Fatalf("env = %+v, want 0.0.0.0:9000", got)
	}
	if got.Addr() != "0.0.0.0:9000" {
		t.Fatalf("Addr() = %q, want 0.0.0.0:9000", got.Addr())
	}
}

func TestResolveServerConfigFlagsOverrideEnvironment(t *testing.T) {
	got, err := resolveServerConfig("10.0.0.5", "7000", env(map[string]string{
		"BACKEND_HOST": "0.0.0.0",
		"BACKEND_PORT": "9000",
	}))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "10.0.0.5" || got.Port != 7000 {
		t.Fatalf("flags = %+v, want 10.0.0.5:7000", got)
	}
}

func TestResolveServerConfigFlagsWithoutEnvironment(t *testing.T) {
	got, err := resolveServerConfig("127.0.0.1", "8030", env(nil))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "127.0.0.1" || got.Port != 8030 {
		t.Fatalf("flags = %+v, want 127.0.0.1:8030", got)
	}
}

func TestResolveServerConfigPartialOverride(t *testing.T) {
	got, err := resolveServerConfig("localhost", "", env(map[string]string{
		"BACKEND_PORT": "9000",
	}))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "localhost" || got.Port != 9000 {
		t.Fatalf("partial = %+v, want localhost:9000", got)
	}
}

func TestResolveServerConfigInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "-1", "70000"} {
		if _, err := resolveServerConfig("127.0.0.1", port, env(nil)); err == nil {
			t.Errorf("port %q: expected an error", port)
		}
	}
}

func TestResolveAuthConfigRequiresAllVariables(t *testing.T) {
	complete := map[string]string{
		"JWT_SECRET":   "top-secret",
		"JWT_ISSUER":   "coffee",
		"JWT_AUDIENCE": "coffee-api",
	}
	for _, key := range []string{"JWT_SECRET", "JWT_ISSUER", "JWT_AUDIENCE"} {
		values := make(map[string]string, len(complete))
		for k, v := range complete {
			if k != key {
				values[k] = v
			}
		}
		if _, err := resolveAuthConfig(env(values)); err == nil {
			t.Errorf("missing %s: expected an error", key)
		}
	}
	// No development fallback is allowed even with APP_ENV set.
	if _, err := resolveAuthConfig(env(map[string]string{"APP_ENV": "development"})); err == nil {
		t.Error("expected an error when JWT_SECRET is unset even in development mode")
	}
}

func TestResolveAuthConfigFromEnvironment(t *testing.T) {
	got, err := resolveAuthConfig(env(map[string]string{
		"JWT_SECRET":   "top-secret",
		"JWT_ISSUER":   "my-issuer",
		"JWT_AUDIENCE": "my-audience",
	}))
	if err != nil {
		t.Fatalf("resolveAuthConfig: %v", err)
	}
	if got.Secret != "top-secret" || got.Issuer != "my-issuer" || got.Audience != "my-audience" {
		t.Fatalf("resolved = %+v, want explicit values", got)
	}
}
