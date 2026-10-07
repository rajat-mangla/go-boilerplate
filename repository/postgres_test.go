package repository

import (
	"net/url"
	"testing"

	"github.com/rajat-mangla/go-boilerplate/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectionURLEscapesCredentials(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "app user",
		Password: "p@ss/word",
		Name:     "app",
	}

	connectionURL, err := ConnectionURL(cfg)
	require.NoError(t, err)
	parsed, err := url.Parse(connectionURL)
	require.NoError(t, err)
	require.NotNil(t, parsed.User)

	user := parsed.User.Username()
	password, _ := parsed.User.Password()
	assert.Equal(t, cfg.User, user)
	assert.Equal(t, cfg.Password, password)
	assert.Equal(t, "localhost:5432", parsed.Host)
	assert.Equal(t, "/app", parsed.Path)
	assert.Equal(t, "disable", parsed.Query().Get("sslmode"))
}

func TestConnectionURLRejectsInvalidPort(t *testing.T) {
	_, err := ConnectionURL(config.DatabaseConfig{
		Host: "localhost",
		Port: 70000,
		User: "postgres",
		Name: "app",
	})
	assert.Error(t, err)
}
