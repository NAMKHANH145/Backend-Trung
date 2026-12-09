// Package config loads and validates backend process configuration.
//
// Trimmed paper fork: only the fields the data-path binary (cmd/cloud3)
// consumes remain — database pool, server port, shutdown timeout and the
// MQTT telemetry ingress block (ingress.go). Platform subsystems that were
// removed from this fork (HTTP API, digital twin, media, websockets,
// credentials, user management) no longer have configuration here.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// LookupFunc returns an environment value and whether it is set.
type LookupFunc func(string) (string, bool)

// Config contains the settings the paper data-path server requires.
type Config struct {
	Ingress                IngressConfig
	ServerPort             int
	DatabaseURL            string
	DatabaseMaxConns       int32
	DatabaseMinConns       int32
	DatabaseConnectTimeout time.Duration
	ShutdownTimeout        time.Duration
}

// LoadFromEnvironment loads configuration from the process environment.
func LoadFromEnvironment() (Config, error) {
	return Load(os.LookupEnv)
}

// Load parses and validates configuration using lookup.
func Load(lookup LookupFunc) (Config, error) {
	databaseURL, ok := nonEmpty(lookup, "DATABASE_URL")
	if !ok {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	parsedURL, err := url.Parse(databaseURL)
	if err != nil || (parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") || parsedURL.Host == "" {
		return Config{}, fmt.Errorf("DATABASE_URL must be a valid postgres URL")
	}

	cfg := Config{DatabaseURL: databaseURL}
	if cfg.ServerPort, err = integer(lookup, "SERVER_PORT", 8080, 1, 65535); err != nil {
		return Config{}, err
	}
	maxConns, err := integer(lookup, "DATABASE_MAX_CONNS", 10, 1, 1000)
	if err != nil {
		return Config{}, err
	}
	cfg.DatabaseMaxConns = int32(maxConns)
	minConns, err := integer(lookup, "DATABASE_MIN_CONNS", 1, 0, maxConns)
	if err != nil {
		return Config{}, err
	}
	cfg.DatabaseMinConns = int32(minConns)
	if cfg.DatabaseConnectTimeout, err = duration(lookup, "DATABASE_CONNECT_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = duration(lookup, "SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	// No credential subsystem in this fork: the ingress pool reservation
	// checks worker connections only.
	if cfg.Ingress, err = loadIngress(lookup, cfg.DatabaseMaxConns, false, cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func nonEmpty(lookup LookupFunc, key string) (string, bool) {
	value, ok := lookup(key)
	value = strings.TrimSpace(value)
	return value, ok && value != ""
}

func valueOrDefault(lookup LookupFunc, key, fallback string) string {
	if value, ok := nonEmpty(lookup, key); ok {
		return value
	}
	return fallback
}

func integer(lookup LookupFunc, key string, fallback, minimum, maximum int) (int, error) {
	raw, ok := nonEmpty(lookup, key)
	if !ok {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, minimum, maximum)
	}
	return value, nil
}

func integer64(lookup LookupFunc, key string, fallback, minimum, maximum int64) (int64, error) {
	raw, ok := nonEmpty(lookup, key)
	if !ok {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, minimum, maximum)
	}
	return value, nil
}

func duration(lookup LookupFunc, key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := nonEmpty(lookup, key)
	if !ok {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s has invalid duration syntax: %w", key, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return value, nil
}

func boundedDuration(lookup LookupFunc, key string, fallback, minimum, maximum time.Duration) (time.Duration, error) {
	raw, ok := nonEmpty(lookup, key)
	if !ok {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s must be a duration between %s and %s", key, minimum, maximum)
	}
	return value, nil
}
