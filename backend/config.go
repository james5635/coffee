package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	defaultHost        = "127.0.0.1"
	defaultPort        = 8030
	defaultJWTIssuer   = "coffee"
	defaultJWTAudience = "coffee-api"
	// devJWTSecret is used only when APP_ENV=development explicitly opts in.
	devJWTSecret = "development-secret-do-not-use-in-production"
)

// serverConfig is the resolved HTTP listen address.
type serverConfig struct {
	Host string
	Port int
}

// authConfig is the resolved JWT signing configuration for access tokens.
type authConfig struct {
	Secret   string
	Issuer   string
	Audience string
}

// resolveAuthConfig requires JWT_SECRET outside an explicit development mode
// (APP_ENV=development) so a deployment never signs access tokens with a
// publicly known fallback key. Issuer and audience have application defaults.
func resolveAuthConfig(getenv func(string) string) (authConfig, error) {
	secret := strings.TrimSpace(getenv("JWT_SECRET"))
	if secret == "" {
		if !strings.EqualFold(strings.TrimSpace(getenv("APP_ENV")), "development") {
			return authConfig{}, errors.New("JWT_SECRET is required outside APP_ENV=development")
		}
		secret = devJWTSecret
	}
	return authConfig{
		Secret:   secret,
		Issuer:   firstNonEmpty(getenv("JWT_ISSUER"), defaultJWTIssuer),
		Audience: firstNonEmpty(getenv("JWT_AUDIENCE"), defaultJWTAudience),
	}, nil
}

// Addr returns the host:port address the HTTP server listens on.
func (c serverConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// resolveServerConfig resolves the listen address with the precedence
// flag > environment > default. An empty flag or environment value falls
// through to the next source.
func resolveServerConfig(flagHost, flagPort string, getenv func(string) string) (serverConfig, error) {
	host := firstNonEmpty(flagHost, getenv("BACKEND_HOST"), defaultHost)
	portValue := firstNonEmpty(flagPort, getenv("BACKEND_PORT"), strconv.Itoa(defaultPort))
	port, err := strconv.Atoi(portValue)
	if err != nil || port < 1 || port > 65535 {
		return serverConfig{}, fmt.Errorf("invalid port %q: must be an integer between 1 and 65535", portValue)
	}
	return serverConfig{Host: host, Port: port}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
