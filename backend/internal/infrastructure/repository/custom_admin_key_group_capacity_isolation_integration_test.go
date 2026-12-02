//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/stretchr/testify/require"
)

func TestScopedAdminCapacityGroupIDsRuleIsolation(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	repo := newGroupRepositoryWithSQL(tx.Client(), tx)
	insert := func(name, platform, status string, deleted bool) int64 {
		t.Helper()
		var id int64
		err := scanSingleRow(ctx, tx, `INSERT INTO groups (name, platform, status, deleted_at)
			VALUES ($1, $2, $3, CASE WHEN $4 THEN NOW() END) RETURNING id`,
			[]any{"batch03-capacity-" + name, platform, status, deleted}, &id)
		require.NoError(t, err)
		return id
	}
	openAI := insert("openai", "openai", "active", false)
	anthropic := insert("anthropic", "anthropic", "active", false)
	crossed := insert("crossed", "anthropic", "active", false)
	inactive := insert("inactive", "openai", "inactive", false)
	deleted := insert("deleted", "openai", "active", true)
	listOnly := insert("list-only", "openai", "active", false)

	// The crossed group matches the ID in the first rule and the platform in the second.
	rules := []adminaccess.Rule{
		{Permissions: []string{"groups.capacity.read"}, Platforms: []string{"openai"}, GroupIDs: []int64{openAI, crossed, inactive, deleted}},
		{Permissions: []string{"groups.capacity.read"}, Platforms: []string{"anthropic"}, GroupIDs: []int64{anthropic}},
		{Permissions: []string{"groups.list.read"}, GroupIDs: []int64{listOnly}},
	}
	for _, tc := range []struct {
		name  string
		rules []adminaccess.Rule
		want  []int64
	}{
		{"both capacity grants", rules, []int64{openAI, anthropic}},
		{"second grant alone", rules[1:], []int64{anthropic}},
		{"list permission alone", rules[2:], []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			principal := &adminaccess.Principal{Policy: adminaccess.Policy{Rules: tc.rules}}
			ids, err := repo.ListScopedAdminCapacityGroupIDs(adminaccess.WithPrincipal(ctx, principal))
			require.NoError(t, err)
			require.Equal(t, tc.want, ids)
		})
	}
	_, err := repo.ListScopedAdminCapacityGroupIDs(ctx)
	require.Error(t, err)
}
