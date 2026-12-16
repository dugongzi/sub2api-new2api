//go:build integration

package repository

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMonitorProviderMigrationUpgrade(t *testing.T) {
	const forward = "390_preserve_multimodal_monitor_provider.sql"
	providers := []string{"openai", "anthropic", "gemini", "grok", "kimi", "zhipu", "deepseek", "minimax", "opencode_go", "multimodal"}
	for _, applied := range []bool{false, true} {
		name := "pending_389_with_legacy_rows"
		if applied {
			name = "already_applied_389"
		}
		t.Run(name, func(t *testing.T) {
			db := activityMigrationDB(t)
			ctx := context.Background()
			tables := []string{"channel_monitors", "channel_monitor_request_templates"}
			for _, table := range tables {
				_, err := db.Exec("CREATE TABLE " + table + " (id BIGSERIAL PRIMARY KEY, provider TEXT NOT NULL, payload TEXT NOT NULL DEFAULT 'unchanged')")
				require.NoError(t, err)
			}
			legacy, err := migrations.FS.ReadFile("253_add_multimodal_platform.sql")
			require.NoError(t, err)
			// Execute the real historical monitor constraints without unrelated tables.
			legacySQL := string(legacy)
			legacySQL = legacySQL[strings.Index(legacySQL, "ALTER TABLE channel_monitors"):]
			_, err = db.Exec(legacySQL)
			require.NoError(t, err)
			original, err := migrations.FS.ReadFile(ollamaMonitorProviderMigration)
			require.NoError(t, err)
			files := fstest.MapFS{}
			for _, file := range []string{ollamaMonitorProviderMigration, forward} {
				data, err := migrations.FS.ReadFile(file)
				require.NoError(t, err)
				files[file] = &fstest.MapFile{Data: data}
			}
			if applied {
				_, err = db.Exec(string(original))
				require.NoError(t, err)
				_, err = db.Exec(schemaMigrationsTableDDL)
				require.NoError(t, err)
				_, err = db.Exec("INSERT INTO schema_migrations(filename,checksum) VALUES ($1,$2)", ollamaMonitorProviderMigration, ollamaMonitorProviderChecksum)
				require.NoError(t, err)
			} else {
				for _, table := range tables {
					for _, provider := range providers {
						_, err = db.Exec("INSERT INTO "+table+" (provider) VALUES ($1)", provider)
						require.NoError(t, err)
					}
				}
				// Reproduce the published migration failure before exercising the repair.
				tx, err := db.BeginTx(ctx, nil)
				require.NoError(t, err)
				_, err = tx.Exec(string(original))
				require.ErrorContains(t, err, "violated by some row")
				require.NoError(t, tx.Rollback())
			}
			require.NoError(t, applyMigrationsFS(ctx, db, files))
			require.NoError(t, applyMigrationsFS(ctx, db, files))
			var checksum string
			require.NoError(t, db.QueryRow("SELECT checksum FROM schema_migrations WHERE filename=$1", ollamaMonitorProviderMigration).Scan(&checksum))
			require.Equal(t, ollamaMonitorProviderChecksum, checksum)
			for _, table := range tables {
				if !applied {
					var count int
					require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table+" WHERE payload='unchanged'").Scan(&count))
					require.Equal(t, len(providers), count)
				}
				for _, provider := range append(providers, "ollama_cloud", "antigravity") {
					_, err = db.Exec("INSERT INTO "+table+" (provider) VALUES ($1)", provider)
					require.NoError(t, err)
				}
				_, err = db.Exec("INSERT INTO " + table + " (provider) VALUES ('invalid_provider')")
				require.Error(t, err)
				var validated bool
				require.NoError(t, db.QueryRow("SELECT convalidated FROM pg_constraint WHERE conrelid=$1::regclass AND conname=$2", table, table+"_provider_check").Scan(&validated))
				require.True(t, validated)
			}
		})
	}
}
