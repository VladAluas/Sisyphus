// Package config exposes the internal configuration to the application
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost string
	DBPort string
	DBName string
	DBUser string
	DBPass string

	OpenBaoAddress  string
	OpenBaoRoleID   string
	OpenBaoSecretID string
	OpenBaoMount    string
	MinIOEndpoint   string
	MinIOAccessKey  string
	MinIOSecretKey  string
	MinIOUseSSL     bool
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("error loading .env file: %w", err)
	}
	mount := os.Getenv("OPENBAO_KV_MOUNT")
	// Aedile Compose files can still supply the older mount setting.
	if mount == "" {
		mount = os.Getenv("OPENBAO_MOUNT")
	}
	if mount == "" {
		mount = "secret"
	}
	useSSL := true
	if value := os.Getenv("MINIO_USE_SSL"); value != "" {
		var err error
		useSSL, err = strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("MINIO_USE_SSL must be a boolean: %w", err)
		}
	}
	cfg := Config{
		DBHost: os.Getenv("METADATA_HOST"),
		DBPort: os.Getenv("METADATA_PORT"),
		DBName: os.Getenv("METADATA_NAME"),

		OpenBaoAddress: os.Getenv("OPENBAO_ADDR"),
		OpenBaoMount:   mount,
		MinIOEndpoint:  os.Getenv("MINIO_ENDPOINT"),
		MinIOUseSSL:    useSSL,
	}
	// File-backed credentials support Docker secret mounts, with direct values taking precedence for local runs.
	for _, secret := range []struct {
		name  string
		value *string
	}{
		{"METADATA_USER", &cfg.DBUser},
		{"METADATA_PASSWORD", &cfg.DBPass},
		{"OPENBAO_ROLE_ID", &cfg.OpenBaoRoleID},
		{"OPENBAO_SECRET_ID", &cfg.OpenBaoSecretID},
		{"MINIO_ACCESS_KEY", &cfg.MinIOAccessKey},
		{"MINIO_SECRET_KEY", &cfg.MinIOSecretKey},
	} {
		*secret.value = os.Getenv(secret.name)
		path := os.Getenv(secret.name + "_FILE")
		if *secret.value != "" || path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read %s_FILE: %w", secret.name, err)
		}
		*secret.value = strings.TrimSpace(string(data))
	}
	return cfg, nil
}
