package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	_ "github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
	"github.com/stretchr/testify/require"
)

// Uses session-local tables only. CANVAS_TEST_DSN points to a PostgreSQL test DB.
func TestCanvasPostgres(t *testing.T) {
	dsn := os.Getenv("CANVAS_TEST_DSN")
	if dsn == "" {
		t.Skip("requires CANVAS_TEST_DSN")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	_, err = db.Exec(`CREATE TEMP TABLE accounts(id bigint primary key,name text,platform text,type text,notes text,rate_multiplier numeric,extra jsonb,deleted_at timestamptz);
 CREATE TEMP TABLE groups(id bigint primary key,name text,platform text,description text,rate_multiplier numeric,model_routing_enabled boolean,model_routing jsonb,deleted_at timestamptz);
 CREATE TEMP TABLE account_groups(account_id bigint,group_id bigint,priority int,models jsonb,primary key(account_id,group_id));
 CREATE TEMP TABLE scheduler_outbox(event_type text,account_id bigint,group_id bigint,payload jsonb,dedup_key text);CREATE UNIQUE INDEX ON scheduler_outbox(dedup_key) WHERE dedup_key IS NOT NULL;
 INSERT INTO accounts VALUES(1,'one','openai','oauth',null,5,'{"upstream_billing_probe":{"status":"ok","data":{"resolved_rate_multiplier":1}},"upstream_billing_manual_rate":3}',null),(2,'two','openai','apikey',null,2,'{"upstream_billing_manual_rate":2}',null),(3,'three','openai','oauth',null,1,'{"upstream_billing_probe":{"data":{"resolved_rate_multiplier":"x"}},"upstream_billing_manual_rate":"y"}',null);
 INSERT INTO groups VALUES(1,'group','openai',null,2,true,'{"model":[2,1,20]}',null),(2,'empty','openai',null,0,false,null,null);
 INSERT INTO account_groups VALUES(1,1,1),(2,1,2);
 ALTER TABLE accounts ADD status text DEFAULT 'active', ADD schedulable boolean DEFAULT true, ADD overload_until timestamptz, ADD rate_limit_reset_at timestamptz, ADD temp_unschedulable_until timestamptz, ADD expires_at timestamptz, ADD auto_pause_on_expired boolean DEFAULT true;
 ALTER TABLE groups ADD status text DEFAULT 'active', ADD require_oauth_only boolean DEFAULT false, ADD profit_control_enabled boolean DEFAULT true, ADD profit_min_margin numeric DEFAULT 0.1, ADD profit_safety_buffer numeric DEFAULT 0.05, ADD profit_use_account_rate boolean DEFAULT false;
 UPDATE accounts SET rate_limit_reset_at=now()+interval '10 minutes' WHERE id=1`)
	require.NoError(t, err)
	r := &accountRepository{sql: db}
	read := func(ctx context.Context, q service.CanvasQuery) map[string]any {
		t.Helper()
		data, e := r.ReadCanvas(ctx, q)
		require.NoError(t, e, q.Scene)
		var v map[string]any
		require.NoError(t, json.Unmarshal(data, &v))
		return v
	}
	search := read(ctx, service.CanvasQuery{Scene: "search", Kind: "group", Q: "OPENAI", Limit: 1})
	require.EqualValues(t, 2, search["total"])
	require.Len(t, search["items"], 1)
	nav := read(ctx, service.CanvasQuery{Scene: "navigation", Kind: "group", Limit: 15})
	require.EqualValues(t, 2, nav["total"])
	require.Equal(t, map[string]any{"account": float64(3), "group": float64(2)}, nav["totals"])
	require.NotContains(t, search, "totals")
	detail := func(ctx context.Context, kind string, id int64) map[string]any {
		return read(ctx, service.CanvasQuery{Scene: "details", Kind: kind, ID: id})
	}
	account := detail(ctx, "account", 1)
	require.Equal(t, "rate_limited", account["status"])
	require.Equal(t, true, account["schedulable"])
	require.Equal(t, false, account["ungrouped"])
	relations, ok := account["relations"].([]any)
	if !ok {
		t.Fatalf("account relations type = %T", account["relations"])
	}
	require.Len(t, relations, 1)
	relation, ok := relations[0].(map[string]any)
	if !ok {
		t.Fatalf("account relation type = %T", relations[0])
	}
	require.EqualValues(t, 1, relation["priority"])
	// A manually entered upstream rate beats the probe, and the account's own multiplier stays separate.
	require.EqualValues(t, 3, account["rate_multiplier"])
	require.Equal(t, "manual", account["cost_source"])
	require.EqualValues(t, 5, account["account_rate_multiplier"])
	manual := detail(ctx, "account", 2)
	require.EqualValues(t, 2, manual["rate_multiplier"])
	require.Equal(t, "manual", manual["cost_source"])
	unknown := detail(ctx, "account", 3)
	require.EqualValues(t, 1, unknown["rate_multiplier"], "non-numeric upstream rates fall back to the account rate")
	require.Equal(t, "account", unknown["cost_source"])
	_, err = db.Exec(`UPDATE accounts SET schedulable=false, rate_multiplier=NULL WHERE id=3`)
	require.NoError(t, err)
	orphan := detail(ctx, "account", 3)
	require.Equal(t, true, orphan["ungrouped"])
	require.Equal(t, "active", orphan["status"])
	require.Equal(t, false, orphan["schedulable"])
	require.NotContains(t, orphan, "rate_multiplier")
	require.NotContains(t, orphan, "expired")
	_, err = db.Exec(`UPDATE accounts SET expires_at=now()-interval '1 day' WHERE id=2; UPDATE groups SET require_oauth_only=true WHERE id=2`)
	require.NoError(t, err)
	require.Equal(t, true, detail(ctx, "account", 2)["expired"])
	require.Equal(t, true, detail(ctx, "group", 2)["require_oauth_only"])
	require.NotContains(t, detail(ctx, "group", 1), "require_oauth_only")
	group := detail(ctx, "group", 1)
	require.EqualValues(t, -1, group["min_spread"])
	require.EqualValues(t, 0, group["max_spread"])
	require.EqualValues(t, -.5, group["min_margin"])
	require.EqualValues(t, .1, group["profit_min_margin"])
	require.EqualValues(t, .05, group["profit_safety_buffer"])
	require.Equal(t, false, group["profit_use_account_rate"])
	// A group that opts into the account rate still honors manual upstream rates (3 and 2 against a price of 2).
	_, err = db.Exec(`UPDATE groups SET profit_use_account_rate=true WHERE id=1`)
	require.NoError(t, err)
	byAccount := detail(ctx, "group", 1)
	require.EqualValues(t, -1, byAccount["min_spread"])
	require.EqualValues(t, 0, byAccount["max_spread"])
	byAccountMembers, ok := read(ctx, service.CanvasQuery{Scene: "members", Kind: "group", ID: 1, Limit: 20})["items"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, byAccountMembers)
	firstByAccount, ok := byAccountMembers[0].(map[string]any)
	require.True(t, ok)
	require.EqualValues(t, 3, firstByAccount["rate_multiplier"])
	require.Equal(t, "manual", firstByAccount["cost_source"])
	_, err = db.Exec(`UPDATE groups SET profit_use_account_rate=false WHERE id=1`)
	require.NoError(t, err)
	require.Nil(t, detail(ctx, "group", 2)["min_margin"])
	require.Equal(t, "oauth", account["type"])
	require.Equal(t, true, group["orderable"])
	groupProfit, ok := group["profit"].(map[string]any)
	require.True(t, ok, "group details carry a profit projection")
	require.EqualValues(t, .1, groupProfit["profit_min_margin"])
	require.Contains(t, group, "routing")
	hidden := adminaccess.WithPrincipal(ctx, &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{"accounts.read"}, AllGroups: true, AccountTypes: []string{"oauth"}}}}})
	masked := detail(hidden, "account", 1)
	require.NotContains(t, masked, "ungrouped")
	require.NotContains(t, masked, "rate_multiplier")
	require.Empty(t, masked["relations"])
	restricted := adminaccess.WithPrincipal(ctx, &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{
		{Permissions: []string{"accounts.read"}, AllGroups: true, AccountTypes: []string{"oauth", "apikey"}},
		{Permissions: []string{"groups.list.read"}, AllGroups: true},
	}}})
	restrictedGroup := detail(restricted, "group", 1)
	require.NotContains(t, restrictedGroup, "profit")
	require.Equal(t, false, restrictedGroup["orderable"])
	q := service.CanvasQuery{Limit: 1, Scene: "graph"}
	g := read(ctx, q)
	require.Len(t, g["accounts"], 1)
	edges, ok := g["edges"].([]any)
	if !ok {
		t.Fatalf("graph edges type = %T", g["edges"])
	}
	require.Len(t, edges, 1)
	edge, ok := edges[0].(map[string]any)
	if !ok {
		t.Fatalf("graph edge type = %T", edges[0])
	}
	require.EqualValues(t, 3, edge["rate_multiplier"])
	groups, ok := g["groups"].([]any)
	if !ok {
		t.Fatalf("graph groups type = %T", g["groups"])
	}
	require.Len(t, groups, 1, "orphan groups get their own batch after the account batches")
	graphGroup, ok := groups[0].(map[string]any)
	if !ok {
		t.Fatalf("graph group type = %T", groups[0])
	}
	require.EqualValues(t, 1, graphGroup["id"])
	require.EqualValues(t, -1, graphGroup["min_spread"])
	require.Equal(t, true, graphGroup["profit_control_enabled"])
	require.EqualValues(t, 2, graphGroup["relation_count"])
	require.Equal(t, true, graphGroup["orderable"])
	require.EqualValues(t, 3, g["total_accounts"])
	require.EqualValues(t, 4, g["total_batches"])
	require.EqualValues(t, 1, g["page_size"])
	q.FocusKind = "group"
	q.FocusID = 2
	orphanBatch := read(ctx, q)
	require.Equal(t, "3", orphanBatch["cursor"])
	require.Len(t, orphanBatch["groups"], 1)
	require.Empty(t, orphanBatch["accounts"])
	candidates := func(kind string, id int64, batch bool) map[string]any {
		return read(ctx, service.CanvasQuery{Scene: "candidates", Kind: kind, ID: id, Limit: 1, HasBatch: batch})
	}
	require.EqualValues(t, 2, candidates("account", 3, false)["total"])
	require.EqualValues(t, 1, candidates("account", 3, true)["total"], "groups drawn in the batch are not candidates")
	require.EqualValues(t, 2, candidates("group", 1, true)["total"], "accounts drawn in the batch are not candidates")
	// The candidate page size and the drawn batch size are independent parameters.
	wide := read(ctx, service.CanvasQuery{Scene: "candidates", Kind: "group", ID: 1, Limit: 10, BatchSize: 1, HasBatch: true})
	require.EqualValues(t, 2, wide["total"])
	require.Len(t, wide["items"], 2, "a larger candidate page is not capped by the batch size")
	whole := read(ctx, service.CanvasQuery{Scene: "candidates", Kind: "group", ID: 1, Limit: 10, BatchSize: 3, HasBatch: true})
	wholeTotal, ok := whole["total"].(float64)
	require.True(t, ok, "candidate total type = %T", whole["total"])
	wideTotal, ok := wide["total"].(float64)
	require.True(t, ok, "candidate total type = %T", wide["total"])
	require.Less(t, wholeTotal, wideTotal, "a larger drawn batch excludes more of its accounts")
	linkedItems, ok := candidates("group", 1, false)["items"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, linkedItems)
	linked, ok := linkedItems[0].(map[string]any)
	require.True(t, ok, "candidate item type = %T", linkedItems[0])
	require.Equal(t, true, linked["connected"])
	require.EqualValues(t, 1, linked["link_priority"], "connected candidates carry the saved link priority so the canvas can draw that link")
	graphVersion, ok := g["version"].(string)
	if !ok {
		t.Fatalf("graph version type = %T", g["version"])
	}
	q = service.CanvasQuery{Scene: "export", Scope: "filtered", Version: graphVersion}
	require.Len(t, read(ctx, q)["edges"], 2)
	for _, scene := range []string{"members", "navigation", "candidates", "search", "details", "model-routing", "profit"} {
		q = service.CanvasQuery{Scene: scene, Limit: 1, Kind: "group", ID: 1}
		v := read(ctx, q)
		if scene == "members" {
			require.EqualValues(t, 2, v["total"])
			require.Equal(t, "1", v["next_cursor"])
		}
		if scene == "profit" {
			require.EqualValues(t, -1, v["min_spread"])
		}
	}
	pr := &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{"accounts.read", "accounts.groups", "groups.list.read"}, AllGroups: true, AccountTypes: []string{"oauth"}}}}}
	limited := adminaccess.WithPrincipal(ctx, pr)
	q = service.CanvasQuery{Scene: "members", Kind: "group", ID: 1, Limit: 20}
	m := read(limited, q)
	require.EqualValues(t, 1, m["total"])
	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("member items type = %T", m["items"])
	}
	require.NotEmpty(t, items)
	firstMember, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("member item type = %T", items[0])
	}
	require.Nil(t, firstMember["rate_multiplier"])
	require.EqualValues(t, 1, firstMember["priority"])
	require.Equal(t, "rate_limited", firstMember["status"])
	require.Equal(t, true, firstMember["schedulable"])
	fullMemberView := read(ctx, q)
	fullItems, ok := fullMemberView["items"].([]any)
	if !ok {
		t.Fatalf("full member items type = %T", fullMemberView["items"])
	}
	require.NotEmpty(t, fullItems)
	fullMember, ok := fullItems[0].(map[string]any)
	if !ok {
		t.Fatalf("full member item type = %T", fullItems[0])
	}
	require.EqualValues(t, 3, fullMember["rate_multiplier"])
	require.Equal(t, "manual", fullMember["cost_source"])
	for _, key := range []string{"min_spread", "max_spread", "min_margin", "profit_control_enabled", "profit_min_margin", "profit_safety_buffer"} {
		require.NotContains(t, detail(limited, "group", 1), key)
	}
	_, err = r.ReadCanvas(limited, service.CanvasQuery{Scene: "profit", Kind: "group", ID: 1})
	require.Error(t, err)
	limitedVersion, ok := m["version"].(string)
	if !ok {
		t.Fatalf("limited member version type = %T", m["version"])
	}
	changes := service.CanvasChanges{Versions: map[int64]string{1: limitedVersion}, Operations: []service.CanvasOperation{{Type: "reorder", GroupID: 1, AccountIDs: []int64{1}}}}
	_, err = r.SaveCanvas(limited, changes, false)
	require.Error(t, err)
	fullVersionView := read(ctx, q)
	fullVersion, ok := fullVersionView["version"].(string)
	if !ok {
		t.Fatalf("full member version type = %T", fullVersionView["version"])
	}
	changes.Versions[1] = fullVersion
	changes.Operations = []service.CanvasOperation{{Type: "add", GroupID: 1, AccountID: 3}, {Type: "reorder", GroupID: 1, AccountIDs: []int64{3, 2}}}
	_, err = r.SaveCanvas(ctx, changes, false)
	require.Error(t, err)
	require.EqualValues(t, 2, read(ctx, q)["total"])
	changes.Operations[1].AccountIDs = []int64{3, 2, 1}
	vers, err := r.SaveCanvas(ctx, changes, false)
	require.NoError(t, err)
	require.Equal(t, vers[1], read(ctx, q)["version"])
	_, err = r.SaveCanvas(ctx, changes, false)
	require.ErrorIs(t, err, service.ErrCanvasConflict)
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM scheduler_outbox`).Scan(&n))
	require.Equal(t, 2, n)

	// A membership model list is saved per (group, account), projected on details, members and edges, and an empty list clears it.
	modelsVersion, ok := read(ctx, q)["version"].(string)
	require.True(t, ok)
	_, err = r.SaveCanvas(ctx, service.CanvasChanges{Versions: map[int64]string{2: modelsVersion}, Operations: []service.CanvasOperation{{Type: "models", GroupID: 2, AccountID: 1, Models: []string{"gpt-5"}}}}, false)
	require.Error(t, err, "a model list needs an existing membership")
	_, err = r.SaveCanvas(ctx, service.CanvasChanges{Versions: map[int64]string{1: modelsVersion}, Operations: []service.CanvasOperation{{Type: "models", GroupID: 1, AccountID: 1, Models: []string{"gpt-5", "o3*"}}}}, false)
	require.NoError(t, err)
	var stored string
	require.NoError(t, db.QueryRow(`SELECT models::text FROM account_groups WHERE account_id=1 AND group_id=1`).Scan(&stored))
	require.JSONEq(t, `["gpt-5","o3*"]`, stored)
	_, err = r.SaveCanvas(ctx, service.CanvasChanges{Versions: map[int64]string{1: modelsVersion}, Operations: []service.CanvasOperation{{Type: "models", GroupID: 1, AccountID: 1, Models: []string{"o3"}}}}, false)
	require.ErrorIs(t, err, service.ErrCanvasConflict, "a models edit changes the group version, so a stale draft conflicts")
	modelRelations, ok := detail(ctx, "account", 1)["relations"].([]any)
	require.True(t, ok)
	modelRelation, ok := modelRelations[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, []any{"gpt-5", "o3*"}, modelRelation["models"])
	modelMembers, ok := read(ctx, q)["items"].([]any)
	require.True(t, ok)
	foundMember := false
	for _, raw := range modelMembers {
		member, ok := raw.(map[string]any)
		require.True(t, ok)
		if member["account_id"] == float64(1) {
			foundMember = true
			require.Equal(t, []any{"gpt-5", "o3*"}, member["models"])
		} else {
			require.Nil(t, member["models"])
		}
	}
	require.True(t, foundMember)
	latestGraphVersion, ok := read(ctx, service.CanvasQuery{Limit: 1, Scene: "graph"})["version"].(string)
	require.True(t, ok)
	exportEdges, ok := read(ctx, service.CanvasQuery{Scene: "export", Scope: "filtered", Version: latestGraphVersion})["edges"].([]any)
	require.True(t, ok)
	foundEdge := false
	for _, raw := range exportEdges {
		edge, ok := raw.(map[string]any)
		require.True(t, ok)
		if edge["account_id"] == float64(1) && edge["group_id"] == float64(1) {
			foundEdge = true
			require.Equal(t, []any{"gpt-5", "o3*"}, edge["models"])
		}
	}
	require.True(t, foundEdge)
	clearVersion, ok := read(ctx, q)["version"].(string)
	require.True(t, ok)
	_, err = r.SaveCanvas(ctx, service.CanvasChanges{Versions: map[int64]string{1: clearVersion}, Operations: []service.CanvasOperation{{Type: "models", GroupID: 1, AccountID: 1, Models: []string{}}}}, false)
	require.NoError(t, err)
	var cleared sql.NullString
	require.NoError(t, db.QueryRow(`SELECT models::text FROM account_groups WHERE account_id=1 AND group_id=1`).Scan(&cleared))
	require.False(t, cleared.Valid, "an empty list stores NULL so the account's own models apply")
}
