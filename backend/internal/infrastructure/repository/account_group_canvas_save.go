package repository

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"maps"
	"slices"
	"strings"
)

func canvasDenied() error {
	return infraerrors.Forbidden("CANVAS_ACCESS_DENIED", "Insufficient canvas permissions")
}
func canvasOrderValid(members map[int64]int, ids []int64) bool {
	if len(members) != len(ids) {
		return false
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if _, ok := members[id]; !ok || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// canvasModelsKeySQL renders a membership's model list as the canvasVersion key; NULL,
// empty and non-array values give an empty string.
const canvasModelsKeySQL = `coalesce((SELECT string_agg(t.m, chr(31) ORDER BY t.o) FROM jsonb_array_elements_text(CASE WHEN jsonb_typeof(e.models)='array' THEN e.models END) WITH ORDINALITY AS t(m,o)),'')`

// canvasVersion hashes each member's priority and, when set, its model list (entries joined
// by U+001F). It must match the versions CTE in account_group_canvas_read.go.
func canvasVersion(m map[int64]int, models map[int64]string) string {
	parts := make([]string, 0, len(m))
	for _, id := range slices.Sorted(maps.Keys(m)) {
		part := fmt.Sprintf("%d:%d", id, m[id])
		if key := models[id]; key != "" {
			part += ":" + key
		}
		parts = append(parts, part)
	}
	sum := md5.Sum([]byte(strings.Join(parts, ",")))
	return hex.EncodeToString(sum[:])
}

type canvasAccount struct {
	adminaccess.Account
	mixed bool
}

func canvasLoadAccount(ctx context.Context, tx *sql.Tx, id int64) (canvasAccount, error) {
	var a canvasAccount
	a.ID = id
	var groups []byte
	err := tx.QueryRowContext(ctx, `SELECT platform,type,coalesce(extra->'mixed_scheduling'='true'::jsonb,false),coalesce((SELECT jsonb_agg(group_id) FROM account_groups WHERE account_id=a.id),'[]') FROM accounts a WHERE id=$1 AND deleted_at IS NULL FOR SHARE`, id).Scan(&a.Platform, &a.Type, &a.mixed, &groups)
	if errors.Is(err, sql.ErrNoRows) {
		return a, service.ErrAccountNotFound
	}
	if err == nil {
		err = json.Unmarshal(groups, &a.GroupIDs)
	}
	return a, err
}
func (r *accountRepository) SaveCanvas(ctx context.Context, c service.CanvasChanges, simple bool) (map[int64]string, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	db, ok := r.sql.(*sql.DB)
	if !ok {
		return nil, errors.New("canvas requires transactional database")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// Existing account editors and bulk imports also write account_groups. This lock
	// covers their INSERT/DELETE even when those callers do not take a group lock.
	if _, err = tx.ExecContext(ctx, `LOCK TABLE account_groups IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return nil, err
	}
	pr := adminaccess.RestrictedFromContext(ctx)
	members := map[int64]map[int64]int{}
	before := map[int64]map[int64]int{}
	memberModels := map[int64]map[int64]string{}
	platforms := map[int64]string{}
	accounts := map[int64]canvasAccount{}
	for _, gid := range slices.Sorted(maps.Keys(c.Versions)) {
		var platform string
		err = tx.QueryRowContext(ctx, `SELECT platform FROM groups WHERE id=$1 AND deleted_at IS NULL FOR SHARE`, gid).Scan(&platform)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrGroupNotFound
		}
		if err != nil {
			return nil, err
		}
		if simple && platform == "composite" {
			return nil, service.ErrGroupNotFound
		}
		if pr != nil && !slices.Contains(pr.Policy.GlobalPermissions, "groups.read") && !pr.Policy.AllowsGroupConfig("groups.list.read", gid, platform) {
			return nil, canvasDenied()
		}
		platforms[gid] = platform
		rows, err := tx.QueryContext(ctx, `SELECT e.account_id,e.priority,`+canvasModelsKeySQL+` FROM account_groups e JOIN accounts a ON a.id=e.account_id WHERE e.group_id=$1 AND a.deleted_at IS NULL`, gid)
		if err != nil {
			return nil, err
		}
		m := map[int64]int{}
		mk := map[int64]string{}
		for rows.Next() {
			var id int64
			var p int
			var key string
			if err = rows.Scan(&id, &p, &key); err != nil {
				return nil, errors.Join(err, rows.Close())
			}
			m[id] = p
			if key != "" {
				mk[id] = key
			}
		}
		memberModels[gid] = mk
		err = errors.Join(rows.Err(), rows.Close())
		if err != nil {
			return nil, err
		}
		visible := m
		if pr != nil {
			visible = map[int64]int{}
			for id, p := range m {
				a, err := canvasLoadAccount(ctx, tx, id)
				if err != nil {
					return nil, err
				}
				accounts[id] = a
				if pr.Policy.AllowsGroup("accounts.read", a.Account, gid) {
					visible[id] = p
				}
			}
		}
		if version := canvasVersion(visible, mk); version != c.Versions[gid] {
			return nil, service.ErrCanvasConflict.WithMetadata(map[string]string{"group_id": fmt.Sprint(gid), "version": version})
		}
		members[gid] = m
		before[gid] = maps.Clone(m)
	}
	// Membership model allowlists are applied after adds and reorders so one save can add and narrow.
	type membershipModels struct {
		groupID, accountID int64
		models             []string
	}
	var modelUpdates []membershipModels
	for _, op := range c.Operations {
		m := members[op.GroupID]
		ids := op.AccountIDs
		if op.Type != "reorder" {
			ids = []int64{op.AccountID}
		} else if !canvasOrderValid(m, ids) {
			return nil, service.ErrCanvasConflict
		}
		for _, id := range ids {
			a, ok := accounts[id]
			if !ok {
				a, err = canvasLoadAccount(ctx, tx, id)
				if err != nil {
					return nil, err
				}
				accounts[id] = a
			}
			if pr != nil && (!pr.Policy.AllowsGroup("accounts.groups", a.Account, op.GroupID) || !pr.Policy.AllowsGroup("accounts.read", a.Account, op.GroupID)) {
				return nil, canvasDenied()
			}
		}
		_, exists := m[op.AccountID]
		switch op.Type {
		case "add":
			if exists {
				return nil, service.ErrCanvasConflict
			}
			a := accounts[op.AccountID]
			p := platforms[op.GroupID]
			mixedPlatformCompatible := a.Platform == "antigravity" && a.mixed && (p == "anthropic" || p == "gemini")
			if p != a.Platform && p != "composite" && !mixedPlatformCompatible {
				return nil, service.ErrCanvasInvalid
			}
			priority := 0
			for _, v := range m {
				priority = max(priority, v)
			}
			m[op.AccountID] = priority + 1
		case "remove":
			if !exists {
				return nil, service.ErrCanvasConflict
			}
			delete(m, op.AccountID)
		case "reorder":
			for i, id := range ids {
				m[id] = i + 1
			}
		case "models":
			if !exists {
				return nil, service.ErrCanvasConflict
			}
			models, _ := service.NormalizeMembershipModels(op.Models)
			modelUpdates = append(modelUpdates, membershipModels{groupID: op.GroupID, accountID: op.AccountID, models: models})
		}
	}
	changed := map[int64][]int64{}
	visibleByGroup := map[int64]map[int64]int{}
	for gid, m := range members {
		old := before[gid]
		for id := range old {
			if _, ok := m[id]; !ok {
				if _, err = tx.ExecContext(ctx, `DELETE FROM account_groups WHERE group_id=$1 AND account_id=$2`, gid, id); err != nil {
					return nil, err
				}
				changed[id] = append(changed[id], gid)
			}
		}
		visible := map[int64]int{}
		for id, p := range m {
			if pr == nil || pr.Policy.AllowsGroup("accounts.read", accounts[id].Account, gid) {
				visible[id] = p
			}
			if v, ok := old[id]; ok && v == p {
				continue
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO account_groups(group_id,account_id,priority) VALUES($1,$2,$3) ON CONFLICT(account_id,group_id) DO UPDATE SET priority=excluded.priority`, gid, id, p); err != nil {
				return nil, err
			}
			changed[id] = append(changed[id], gid)
		}
		visibleByGroup[gid] = visible
		for id := range memberModels[gid] {
			if _, ok := m[id]; !ok {
				delete(memberModels[gid], id)
			}
		}
	}
	for _, u := range modelUpdates {
		if _, ok := members[u.groupID][u.accountID]; !ok {
			return nil, service.ErrCanvasConflict
		}
		var stored any
		if len(u.models) > 0 {
			encoded, err := json.Marshal(u.models)
			if err != nil {
				return nil, err
			}
			stored = string(encoded)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE account_groups SET models=$3::jsonb WHERE group_id=$1 AND account_id=$2`, u.groupID, u.accountID, stored); err != nil {
			return nil, err
		}
		if !slices.Contains(changed[u.accountID], u.groupID) {
			changed[u.accountID] = append(changed[u.accountID], u.groupID)
		}
		if len(u.models) > 0 {
			memberModels[u.groupID][u.accountID] = strings.Join(u.models, "\x1f")
		} else {
			delete(memberModels[u.groupID], u.accountID)
		}
	}
	versions := map[int64]string{}
	for gid, visible := range visibleByGroup {
		versions[gid] = canvasVersion(visible, memberModels[gid])
	}
	// The canvas protocol has no mixed-channel confirmation. Require the regular
	// editor when an addition would leave both incompatible channels in a group.
	for gid, m := range members {
		check := false
		for id := range m {
			if _, present := before[gid][id]; !present && slices.Contains([]string{"anthropic", "antigravity", "claude"}, accounts[id].Platform) {
				check = true
				break
			}
		}
		if !check {
			continue
		}
		var mixed bool
		err = tx.QueryRowContext(ctx, `SELECT coalesce(bool_or(a.platform='antigravity') AND bool_or(a.platform IN ('anthropic','claude')),false) FROM account_groups e JOIN accounts a ON a.id=e.account_id AND a.deleted_at IS NULL WHERE e.group_id=$1`, gid).Scan(&mixed)
		if err != nil {
			return nil, err
		}
		if mixed {
			return nil, infraerrors.BadRequest("MIXED_CHANNEL_WARNING", "Confirm mixed scheduling in the account editor")
		}
	}
	for id, groups := range changed {
		if err = enqueueSchedulerOutbox(ctx, tx, service.SchedulerOutboxEventAccountGroupsChanged, &id, nil, buildSchedulerGroupPayload(groups)); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	cacheCtx, cancel := schedulerSnapshotPropagationContext(ctx)
	defer cancel()
	r.syncSchedulerAccountSnapshots(cacheCtx, slices.Sorted(maps.Keys(changed)))
	return versions, nil
}
