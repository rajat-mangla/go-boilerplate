package config_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rajat-mangla/go-boilerplate/config"
	"github.com/stretchr/testify/assert"
)

func TestDatabaseDefaultsAndEnvironmentOverrides(t *testing.T) {
	t.Setenv("DB_ENABLED", "true")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_CONNECT_TIMEOUT", "7s")

	cfg, err := config.NewConfig("")
	assert.NoError(t, err)
	assert.True(t, cfg.DatabaseEnabled)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, 7*time.Second, cfg.Database.ConnectTimeout)
}

func TestLoadSampleDatabaseConfiguration(t *testing.T) {
	t.Setenv("DB_ENABLED", "false")
	t.Setenv("DB_CONNECT_TIMEOUT", "5s")
	cfg, err := config.NewConfig(filepath.Join("..", "sample.application.yml"))
	assert.NoError(t, err)
	assert.False(t, cfg.DatabaseEnabled)
	assert.Equal(t, 5*time.Second, cfg.Database.ConnectTimeout)
}
