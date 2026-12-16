package repository

import (
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMonitorProviderMigrationExecutionCompatibility(t *testing.T) {
	b, err := migrations.FS.ReadFile(ollamaMonitorProviderMigration)
	require.NoError(t, err)
	original := strings.TrimSpace(string(b))
	require.Equal(t, ollamaMonitorProviderChecksum, migrationChecksum(original))
	execution, err := migrationSQLForExecution(ollamaMonitorProviderMigration, migrationChecksum(original), original)
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(execution, "'ollama_cloud', 'multimodal'))"))
	require.Equal(t, original, strings.ReplaceAll(execution, "'ollama_cloud', 'multimodal'))", "'ollama_cloud'))"))
	_, err = migrationSQLForExecution(ollamaMonitorProviderMigration, "unknown", original)
	require.ErrorContains(t, err, "requires original migration")
	_, err = migrationSQLForExecution(ollamaMonitorProviderMigration, ollamaMonitorProviderChecksum, "SELECT 1;")
	require.ErrorContains(t, err, "unexpected provider constraints")
}
