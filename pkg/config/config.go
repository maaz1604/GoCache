package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the configuration for a GoCache node
type Config struct {
	// Node identity
	NodeID   string
	NodeAddr string
	Port     int

	// Consistent hashing
	Replicas int

	// TTL cleanup
	TTLCleanupInterval time.Duration

	// Connection pool
	ConnectionTimeout time.Duration

	// Cluster seeds (other nodes to connect to)
	SeedNodes []string
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		NodeID:             "node1",
		Port:               50051,
		Replicas:           150,
		TTLCleanupInterval: 30 * time.Second,
		ConnectionTimeout:  5 * time.Second,
		SeedNodes:          []string{},
	}
}

// LoadFromEnv loads configuration from environment variables
func LoadFromEnv() *Config {
	cfg := DefaultConfig()

	if nodeID := os.Getenv("GOCACHE_NODE_ID"); nodeID != "" {
		cfg.NodeID = nodeID
	}

	if port := os.Getenv("GOCACHE_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	if replicas := os.Getenv("GOCACHE_REPLICAS"); replicas != "" {
		if r, err := strconv.Atoi(replicas); err == nil {
			cfg.Replicas = r
		}
	}

	if interval := os.Getenv("GOCACHE_TTL_CLEANUP_INTERVAL"); interval != "" {
		if d, err := time.ParseDuration(interval); err == nil {
			cfg.TTLCleanupInterval = d
		}
	}

	if timeout := os.Getenv("GOCACHE_CONNECTION_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.ConnectionTimeout = d
		}
	}

	cfg.NodeAddr = cfg.GetNodeAddress()

	return cfg
}

// GetNodeAddress returns the full address for this node
func (c *Config) GetNodeAddress() string {
	return "localhost:" + strconv.Itoa(c.Port)
}
