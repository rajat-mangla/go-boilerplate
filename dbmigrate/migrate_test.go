package dbmigrate_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rajat-mangla/go-boilerplate/dbmigrate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWritesTimestampedMigrationPair(t *testing.T) {
	directory := t.TempDir()
	startTime := time.Now().Unix()

	upPath, downPath, err := dbmigrate.Create(directory, "add_users")
	require.NoError(t, err, "Create() error")

	pattern := regexp.MustCompile(`^[0-9]+_add_users\.(up|down)\.sql$`)
	require.True(t, pattern.MatchString(filepath.Base(upPath)), "up migration filename = %q, want epoch-based up migration", filepath.Base(upPath))
	require.True(t, pattern.MatchString(filepath.Base(downPath)), "down migration filename = %q, want epoch-based down migration", filepath.Base(downPath))

	versionText, _, _ := strings.Cut(filepath.Base(upPath), "_")
	version, err := strconv.ParseInt(versionText, 10, 64)
	require.NoError(t, err, "parsing version from up migration filename")
	assert.GreaterOrEqual(t, version, startTime)
	assert.LessOrEqual(t, version, time.Now().Unix())
	assert.Equal(t, filepath.Dir(upPath), filepath.Dir(downPath))
	assert.Equal(t, strings.TrimSuffix(filepath.Base(upPath), ".up.sql"), strings.TrimSuffix(filepath.Base(downPath), ".down.sql"))

	secondUpPath, secondDownPath, err := dbmigrate.Create(directory, "add_sessions")
	require.NoError(t, err, "Create() error")
	assert.NotEqual(t, upPath, secondUpPath)
	assert.NotEqual(t, downPath, secondDownPath)

	for _, path := range []string{upPath, downPath, secondUpPath, secondDownPath} {
		_, err := os.Stat(path)
		assert.NoError(t, err, "stat migration file %q", path)
	}
}

func TestCreateAcceptsMigrationNamesOutsideOldWhitelist(t *testing.T) {
	directory := t.TempDir()
	upPath, downPath, err := dbmigrate.Create(directory, "add users")
	require.NoError(t, err)

	for _, path := range []string{upPath, downPath} {
		_, err := os.Stat(path)
		assert.NoError(t, err, "stat migration file %q", path)
	}
}
