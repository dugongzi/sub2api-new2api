package repository

import (
	"fmt"
	"strings"
)

const ollamaMonitorProviderMigration = "389_ollama_cloud_channel_monitor_provider.sql"
const ollamaMonitorProviderChecksum = "6d5c11e66f256cda8bd9faa0ae57cf30f06f62beb9341490a54e81e93c81cf5c"

// Preserve the immutable published migration and its recorded checksum while
// retaining multimodal providers accepted by migration 253. Migration 390 also
// repairs installations that already applied 389 to empty monitoring tables.
func ollamaMonitorMigrationSQL(checksum, content string) (string, error) {
	if checksum != ollamaMonitorProviderChecksum {
		return "", fmt.Errorf("monitor-provider compatibility requires original migration %s checksum %s (file=%s)", ollamaMonitorProviderMigration, ollamaMonitorProviderChecksum, checksum)
	}
	const old = "'ollama_cloud'))"
	if strings.Count(content, old) != 2 {
		return "", fmt.Errorf("unexpected provider constraints in migration %s", ollamaMonitorProviderMigration)
	}
	return strings.ReplaceAll(content, old, "'ollama_cloud', 'multimodal'))"), nil
}
