package repository

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestChannelMonitorBoardTargetIndexesAreConcurrentAndCoverAllTargetModes(t *testing.T) {
	const name = "384_channel_monitor_board_target_indexes_notx.sql"
	content, err := migrations.FS.ReadFile(name)
	require.NoError(t, err)
	sql := string(content)
	require.Contains(t, sql, "idx_channel_monitors_board_active_group")
	require.Contains(t, sql, "idx_channel_monitors_board_passive_channel")
	require.Contains(t, sql, "idx_channel_monitors_board_passive_group")
	nonTx, err := validateMigrationExecutionMode(name, sql)
	require.NoError(t, err)
	require.True(t, nonTx)
}
