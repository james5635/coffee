package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// serverConfig is the resolved HTTP listen address.
type serverConfig struct {
	Host string
	Port int
}

// Addr returns the host:port address the HTTP server listens on.
func (c serverConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// resolveServerConfig resolves the listen address with precedence
// flag > environment. There is no implicit default: callers must supply
// BACKEND_HOST and BACKEND_PORT via flags or the environment.
func resolveServerConfig(flagHost, flagPort string, getenv func(string) string) (serverConfig, error) {
	host := firstNonEmpty(flagHost, getenv("BACKEND_HOST"))
	if host == "" {
		return serverConfig{}, errors.New("BACKEND_HOST is required")
	}
	portValue := firstNonEmpty(flagPort, getenv("BACKEND_PORT"))
	if portValue == "" {
		return serverConfig{}, errors.New("BACKEND_PORT is required")
	}
	port, err := strconv.Atoi(portValue)
	if err != nil || port < 1 || port > 65535 {
		return serverConfig{}, fmt.Errorf("invalid port %q: must be an integer between 1 and 65535", portValue)
	}
	return serverConfig{Host: host, Port: port}, nil
}

// authConfig is the resolved JWT signing configuration.
type authConfig struct {
	Secret   string
	Issuer   string
	Audience string
}

// resolveAuthConfig requires every JWT setting from the environment; there is
// no fallback signing key or issuer/audience default.
func resolveAuthConfig(getenv func(string) string) (authConfig, error) {
	secret, err := requiredEnv(getenv, "JWT_SECRET")
	if err != nil {
		return authConfig{}, err
	}
	issuer, err := requiredEnv(getenv, "JWT_ISSUER")
	if err != nil {
		return authConfig{}, err
	}
	audience, err := requiredEnv(getenv, "JWT_AUDIENCE")
	if err != nil {
		return authConfig{}, err
	}
	return authConfig{Secret: secret, Issuer: issuer, Audience: audience}, nil
}

// requiredEnv returns a trimmed, non-empty environment variable or an error.
func requiredEnv(getenv func(string) string, key string) (string, error) {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
