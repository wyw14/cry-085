package config

import "time"

type Config struct {
	Address        string
	DatabaseURL    string
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
	CommandTimeout time.Duration
	MaxUploadBytes int64
	StorageRoot    string
	SeedDemo       bool
}

func Default() Config {
	return Config{
		Address:        ":8080",
		DatabaseURL:    "postgres://workflow:workflow@localhost:5432/workflow?sslmode=disable",
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     24 * time.Hour,
		CommandTimeout: 5 * time.Second,
		MaxUploadBytes: 10 << 20,
		StorageRoot:    "./var/files",
		SeedDemo:       true,
	}
}
