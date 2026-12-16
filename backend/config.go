package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	defaultHost = "127.0.0.1"
	defaultPort = 8030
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
