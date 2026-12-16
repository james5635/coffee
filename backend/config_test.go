package main

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveServerConfigDefaults(t *testing.T) {
	got, err := resolveServerConfig("", "", env(nil))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "127.0.0.1" || got.Port != 8030 {
		t.Fatalf("defaults = %+v, want 127.0.0.1:8030", got)
	}
	if got.Addr() != "127.0.0.1:8030" {
		t.Fatalf("Addr() = %q, want 127.0.0.1:8030", got.Addr())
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

func TestResolveServerConfigEmptyEnvironmentFallsBack(t *testing.T) {
	got, err := resolveServerConfig("", "", env(map[string]string{
		"BACKEND_HOST": "  ",
		"BACKEND_PORT": "",
	}))
	if err != nil {
		t.Fatalf("resolveServerConfig: %v", err)
	}
	if got.Host != "127.0.0.1" || got.Port != 8030 {
		t.Fatalf("empty env = %+v, want defaults", got)
	}
}

func TestResolveServerConfigInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "-1", "70000"} {
		if _, err := resolveServerConfig("", port, env(nil)); err == nil {
			t.Errorf("port %q: expected an error", port)
		}
	}
}
