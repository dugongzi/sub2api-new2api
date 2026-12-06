package repository

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"strings"
)

// One statement gives each scene a consistent PostgreSQL snapshot. The scope CTEs
// are shared with the writer so membership tokens use the same account ordering.
// On the canvas an account's rate_multiplier is its cost, matching service.ProfitControlAccountCost:
// the manually entered upstream rate always wins, otherwise the upstream-declared probe rate or
// the account's own multiplier. Groups with profit_use_account_rate use account_rate_multiplier
// only when no manual rate is set. Nested CASE keeps each cast behind its type check.
const canvasProbedRate = `CASE WHEN jsonb_typeof(a.extra#>'{upstream_billing_probe,data,resolved_rate_multiplier}')='number' THEN CASE WHEN (a.extra#>>'{upstream_billing_probe,data,resolved_rate_multiplier}')::numeric>0 THEN (a.extra#>>'{upstream_billing_probe,data,resolved_rate_multiplier}')::numeric END END`
const canvasManualRate = `CASE WHEN jsonb_typeof(a.extra->'upstream_billing_manual_rate')='number' THEN CASE WHEN (a.extra->>'upstream_billing_manual_rate')::numeric>=0 THEN (a.extra->>'upstream_billing_manual_rate')::numeric END END`

const canvasScope = `WITH policy AS (SELECT $1::jsonb p), rules AS (
 SELECT jsonb_strip_nulls(value) r FROM policy,jsonb_array_elements(p->'rules')
), a AS (
 SELECT a.id,a.name,a.platform,a.type,a.notes,a.schedulable,
 NOT EXISTS(SELECT FROM account_groups actual JOIN groups ag ON ag.id=actual.group_id AND ag.deleted_at IS NULL WHERE actual.account_id=a.id) ungrouped,
 CASE WHEN a.status <> 'active' THEN a.status WHEN a.temp_unschedulable_until > now() THEN 'temp_unschedulable' WHEN a.rate_limit_reset_at > now() THEN 'rate_limited' WHEN a.overload_until > now() THEN 'overloaded' ELSE a.status END status, CASE WHEN $2 THEN a.rate_multiplier END account_rate_multiplier,
 CASE WHEN $2 THEN coalesce(` + canvasManualRate + `,` + canvasProbedRate + `,a.rate_multiplier) END rate_multiplier,
 CASE WHEN $2 THEN CASE WHEN (` + canvasManualRate + `) IS NOT NULL THEN 'manual' WHEN (` + canvasProbedRate + `) IS NOT NULL THEN 'probe' WHEN a.rate_multiplier IS NOT NULL THEN 'account' END END cost_source,
 coalesce(a.extra->'mixed_scheduling'='true'::jsonb,false) mixed, (a.auto_pause_on_expired AND a.expires_at < now()) expired FROM accounts a WHERE a.deleted_at IS NULL AND ($2 OR EXISTS (
 SELECT 1 FROM rules WHERE r->'permissions' ? 'accounts.read' AND r->'account_types' ? a.type AND
 (coalesce(jsonb_array_length(r->'platforms'),0)=0 OR r->'platforms' ? a.platform) AND
 ((coalesce((r->>'include_ungrouped')::bool,false) AND NOT EXISTS(SELECT FROM account_groups e WHERE e.account_id=a.id)) OR
 EXISTS(SELECT FROM account_groups e WHERE e.account_id=a.id AND ((r->>'all_groups')::bool OR r->'group_ids' @> to_jsonb(ARRAY[e.group_id]))))))
), g AS (
 SELECT g.id,g.name,g.platform, CASE WHEN $2 OR $12 THEN g.description END description, CASE WHEN $2 OR $12 THEN g.rate_multiplier END rate_multiplier,
 g.status,g.require_oauth_only,g.profit_control_enabled,g.profit_min_margin,g.profit_safety_buffer,g.profit_use_account_rate,g.model_routing_enabled,g.model_routing FROM groups g WHERE g.deleted_at IS NULL AND (NOT $3 OR g.platform <> 'composite') AND ($2 OR $12 OR EXISTS(
 SELECT FROM rules WHERE r->'permissions' ? 'groups.list.read' AND ((r->>'all_groups')::bool OR r->'group_ids' @> to_jsonb(ARRAY[g.id])) AND
 (coalesce(jsonb_array_length(r->'platforms'),0)=0 OR r->'platforms' ? g.platform)))
), e AS (SELECT x.account_id,x.group_id,x.priority,nullif(x.models,'[]'::jsonb) models,CASE WHEN a.cost_source='manual' THEN a.rate_multiplier WHEN g.profit_use_account_rate THEN a.account_rate_multiplier ELSE a.rate_multiplier END rate_multiplier FROM account_groups x JOIN a ON a.id=x.account_id JOIN g ON g.id=x.group_id
 WHERE $2 OR EXISTS(SELECT FROM rules WHERE r->'permissions' ? 'accounts.read' AND r->'account_types' ? a.type AND
 (coalesce(jsonb_array_length(r->'platforms'),0)=0 OR r->'platforms' ? a.platform) AND ((r->>'all_groups')::bool OR r->'group_ids' @> to_jsonb(ARRAY[g.id])))),
 versions AS (SELECT g.id, md5(coalesce(string_agg(e.account_id::text||':'||e.priority::text||CASE WHEN ` + canvasModelsKeySQL + `<>'' THEN ':'||` + canvasModelsKeySQL + ` ELSE '' END,',' ORDER BY e.account_id),'')) version FROM g LEFT JOIN e ON e.group_id=g.id GROUP BY g.id),
 profit_stats AS (
 SELECT e.group_id,min(g.rate_multiplier-e.rate_multiplier) min_spread,
 max(g.rate_multiplier-e.rate_multiplier) max_spread,
 min((g.rate_multiplier-e.rate_multiplier)/nullif(g.rate_multiplier,0)) min_margin
 FROM e JOIN g ON g.id=e.group_id WHERE $2 GROUP BY e.group_id
 ), group_profit AS (
 SELECT g.id,jsonb_build_object('profit_control_enabled',g.profit_control_enabled,
 'profit_min_margin',g.profit_min_margin,'profit_safety_buffer',g.profit_safety_buffer,'profit_use_account_rate',g.profit_use_account_rate,
 'min_spread',s.min_spread,'max_spread',s.max_spread,'min_margin',s.min_margin) fields
 FROM g LEFT JOIN profit_stats s ON s.group_id=g.id WHERE $2
 ), nodes AS (
 SELECT a.id,a.name,a.platform,'account' kind,jsonb_strip_nulls(jsonb_build_object(
 'id',a.id,'name',a.name,'platform',a.platform,'type',a.type,'notes',a.notes,'kind','account',
 'status',a.status,'schedulable',a.schedulable,'rate_multiplier',a.rate_multiplier,'account_rate_multiplier',a.account_rate_multiplier,'cost_source',a.cost_source,'expired',CASE WHEN a.expired THEN true END,
 'ungrouped',CASE WHEN a.ungrouped THEN true WHEN EXISTS(SELECT FROM e WHERE e.account_id=a.id) THEN false END)) node FROM a
 UNION ALL
 SELECT g.id,g.name,g.platform,'group',jsonb_strip_nulls(jsonb_build_object('id',g.id,'name',g.name,'platform',g.platform,
 'description',g.description,'status',g.status,'require_oauth_only',CASE WHEN g.require_oauth_only THEN true END,'rate_multiplier',g.rate_multiplier,'version',v.version,'kind','group',
 'relation_count',(SELECT count(*) FROM e WHERE e.group_id=g.id),'orderable',$2) || coalesce(p.fields,'{}'::jsonb))
 FROM g JOIN versions v ON g.id=v.id LEFT JOIN group_profit p ON p.id=g.id),
 params AS (SELECT $4::text platform,$5::text kind,$6::bigint id,$7::text q,$8::int off,$9::int lim,$10::text focus,$11::bigint fid),
 src AS (SELECT n.* FROM nodes n,params p WHERE n.kind=p.kind AND n.id=p.id)
`

// Route targets are intersected with both visible accounts and this group's visible edges for restricted readers.
const canvasRoutingFields = `jsonb_build_object('enabled',g.model_routing_enabled,'rules',coalesce((SELECT jsonb_agg(jsonb_build_object('pattern',pattern,'targets',targets) ORDER BY pattern) FROM (SELECT pattern,(SELECT coalesce(jsonb_agg(jsonb_strip_nulls(jsonb_build_object('id',a.id,'name',a.name)) ORDER BY ord),'[]') FROM jsonb_array_elements_text(ids) WITH ORDINALITY t(id,ord) LEFT JOIN a ON a.id=t.id::bigint WHERE $2 OR EXISTS(SELECT FROM e WHERE e.group_id=g.id AND e.account_id=a.id)) targets FROM jsonb_each(coalesce(g.model_routing,'{}')) rules(pattern,ids)) visible WHERE $2 OR jsonb_array_length(targets)>0),'[]'))`

const canvasPage = `, page AS (SELECT *,row_number() OVER (ORDER BY connected DESC,kind,id) seq FROM hits), tally AS (SELECT count(*) total FROM page)
 SELECT jsonb_build_object('items',coalesce((SELECT jsonb_agg(node ORDER BY seq) FROM page WHERE seq>p.off AND seq<=p.off::bigint+p.lim),'[]'),'total',total,'page_size',p.lim,'next_cursor',CASE WHEN p.off::bigint+p.lim<total THEN (p.off::bigint+p.lim)::text END,'version',coalesce((SELECT version FROM versions WHERE id=p.id AND p.kind='group'),'')) FROM params p,tally `
const canvasCompatible = `(a.platform=g.platform OR g.platform='composite' OR (a.platform='antigravity' AND a.mixed AND g.platform IN ('anthropic','gemini')))`
const canvasPlatformScope = `, fa AS (SELECT a.id,row_number() OVER(ORDER BY a.id)-1 idx FROM a,params p WHERE p.platform='' OR a.platform=p.platform),
 fg AS (SELECT g.id FROM g,params p WHERE p.platform='' OR g.platform IN (p.platform,'composite') OR EXISTS(SELECT FROM e JOIN fa ON fa.id=e.account_id WHERE e.group_id=g.id)),
`

// Groups without a visible member in scope get their own batches after the account batches, so a large
// number of orphan groups cannot crowd the first batch.
// The batch size is a SQL expression: the graph's own limit, or the candidate query's separate batch_size parameter.
func canvasAnchorsFor(batch string) string {
	return ` anchors AS (SELECT id,idx,'account' kind FROM fa UNION ALL SELECT fg.id,((SELECT count(*) FROM fa)+` + batch + `-1)/` + batch + `*` + batch + `+row_number() OVER(ORDER BY fg.id)-1,'group' FROM fg,params p WHERE NOT EXISTS(SELECT FROM e JOIN fa ON fa.id=e.account_id WHERE e.group_id=fg.id)),`
}

var canvasAnchors = canvasAnchorsFor("p.lim")
var canvasGraph = canvasPlatformScope + canvasAnchors + `
 pos AS (SELECT CASE WHEN p.focus='' THEN p.off ELSE coalesce((SELECT min(idx)/p.lim*p.lim FROM anchors WHERE kind=p.focus AND id=p.fid),(SELECT min(idx)/p.lim*p.lim FROM fa JOIN e ON fa.id=e.account_id WHERE p.focus='group' AND e.group_id=p.fid)) END start,p.lim FROM params p),
 batch AS (SELECT anchors.* FROM anchors,pos WHERE idx>=start AND idx<start+lim::bigint), be AS (SELECT e.* FROM e JOIN batch b ON b.kind='account' AND b.id=e.account_id),
 bn AS (SELECT n.id,n.kind,CASE WHEN $13::bool THEN n.node - ARRAY['notes','description','profit_control_enabled','profit_min_margin','profit_safety_buffer','profit_use_account_rate','min_spread','max_spread','min_margin'] ELSE n.node END node FROM nodes n WHERE EXISTS(SELECT FROM batch b WHERE b.kind=n.kind AND b.id=n.id) OR n.kind='group' AND EXISTS(SELECT FROM be WHERE be.group_id=n.id)),
 snapshot AS (SELECT md5(coalesce(string_agg(node::text,',' ORDER BY kind,id),'')) ver FROM nodes WHERE (kind='group' AND id IN(SELECT id FROM fg)) OR (kind='account' AND id IN(SELECT id FROM fa)))
 SELECT jsonb_build_object('accounts',coalesce((SELECT jsonb_agg(node ORDER BY id) FROM bn WHERE kind='account'),'[]'),'groups',coalesce((SELECT jsonb_agg(node ORDER BY id) FROM bn WHERE kind='group'),'[]'),'edges',coalesce((SELECT jsonb_agg(to_jsonb(be) ORDER BY account_id,group_id) FROM be),'[]'),'cursor',start::text,'next_cursor',CASE WHEN EXISTS(SELECT FROM anchors WHERE idx>=start+lim::bigint) THEN (start+lim)::text END,'prev_cursor',CASE WHEN start>0 THEN greatest(start-lim,0)::text END,'version',ver,'total_accounts',(SELECT count(*) FROM fa),'page_size',(SELECT lim FROM params),'total_batches',greatest(1,(SELECT max(idx)/(SELECT lim FROM params)+1 FROM anchors))) FROM pos,snapshot WHERE start IS NOT NULL`

func (r *accountRepository) ReadCanvas(ctx context.Context, q service.CanvasQuery) (result json.RawMessage, err error) {
	pr := adminaccess.RestrictedFromContext(ctx)
	policy := adminaccess.Policy{}
	globalGroups := false
	if pr != nil {
		policy = pr.Policy
		for _, perm := range policy.GlobalPermissions {
			if perm == "groups.read" {
				globalGroups = true
			}
		}
	}
	if policy.Rules == nil {
		policy.Rules = []adminaccess.Rule{}
	}
	encoded, err := json.Marshal(policy)
	if err != nil {
		return nil, err
	}
	var stmt string
	switch q.Scene {
	case "graph", "export":
		stmt = canvasGraph
		if q.Scope == "filtered" {
			q.Offset = 0
			q.Limit = 2147483647
		}
	case "navigation", "search":
		// Navigation also reports both tab totals for the same query, so the left panel needs one read.
		extra := `'{}'::jsonb`
		if q.Scene == "navigation" {
			extra = `jsonb_build_object('totals',jsonb_build_object('account',(SELECT count(*) FROM matched WHERE kind='account'),'group',(SELECT count(*) FROM matched WHERE kind='group')))`
		}
		stmt = canvasPlatformScope + `matched AS (SELECT n.*,false connected FROM nodes n,params p WHERE ((n.kind='account' AND n.id IN(SELECT id FROM fa)) OR (n.kind='group' AND n.id IN(SELECT id FROM fg))) AND (strpos(lower(n.name),lower(p.q))>0 OR strpos(lower(n.platform),lower(p.q))>0 OR n.id::text=p.q)),
 hits AS (SELECT m.* FROM matched m,params p WHERE p.kind='' OR m.kind=p.kind)` + strings.Replace(canvasPage, "jsonb_build_object('items'", extra+"||jsonb_build_object('items'", 1)
	case "candidates":
		// With a batch cursor, candidates exclude nodes already drawn in that batch and follow its platform scope.
		// $9 is the candidate page size; $15 is the graph batch size, so the batch window matches what is drawn.
		stmt = canvasPlatformScope + canvasAnchorsFor("$15::int") + ` cbatch AS (SELECT kind,id FROM anchors WHERE $13::bool AND idx>=$14::bigint AND idx<$14::bigint+$15),
 inbatch AS (SELECT kind,id FROM cbatch UNION SELECT 'group',e.group_id FROM e JOIN cbatch b ON b.kind='account' AND b.id=e.account_id)
 ,pairs AS (SELECT a.id aid,g.id gid,EXISTS(SELECT FROM e WHERE e.account_id=a.id AND e.group_id=g.id) linked FROM a,g,src WHERE ((src.kind='account' AND a.id=src.id) OR (src.kind='group' AND g.id=src.id)) AND ` + canvasCompatible + `), hits AS (SELECT n.id,n.kind,pairs.linked connected,n.node||jsonb_build_object('connected',pairs.linked,'link_priority',(SELECT e.priority FROM e WHERE e.account_id=pairs.aid AND e.group_id=pairs.gid)) node FROM pairs,src JOIN nodes n ON n.kind<>src.kind WHERE n.id=CASE WHEN n.kind='account' THEN aid ELSE gid END
 AND NOT EXISTS(SELECT FROM inbatch WHERE inbatch.kind=n.kind AND inbatch.id=n.id)
 AND (NOT $13::bool OR (n.kind='account' AND n.id IN(SELECT id FROM fa)) OR (n.kind='group' AND n.id IN(SELECT id FROM fg)))) ` + canvasPage + ` WHERE EXISTS(SELECT FROM src)`
	case "members":
		stmt = `, members AS (SELECT e.priority,e.models,e.account_id,a.name,a.platform,a.status,a.schedulable,e.rate_multiplier,CASE WHEN a.cost_source='manual' THEN 'manual' WHEN (src.node->>'profit_use_account_rate')::bool THEN CASE WHEN e.rate_multiplier IS NOT NULL THEN 'account' END ELSE a.cost_source END cost_source FROM src JOIN e ON e.group_id=src.id JOIN a ON a.id=e.account_id), tally AS(SELECT count(*) total FROM members) SELECT jsonb_build_object('items',coalesce((SELECT jsonb_agg(to_jsonb(m) ORDER BY priority,account_id) FROM (SELECT * FROM members ORDER BY priority,account_id LIMIT $9 OFFSET $8)m),'[]'),'total',total,'next_cursor',CASE WHEN $8::bigint+$9<total THEN ($8::bigint+$9)::text END,'version',src.node->'version') FROM src,tally`
	case "details":
		stmt = ` SELECT src.node||jsonb_build_object('relations',coalesce((SELECT jsonb_agg(n.node || jsonb_strip_nulls(jsonb_build_object('priority',e.priority,'models',e.models)) ORDER BY e.priority,n.id) FROM e JOIN nodes n ON (n.kind='account' AND n.id=e.account_id) OR (n.kind='group' AND n.id=e.group_id) WHERE (src.kind='account' AND e.account_id=src.id AND n.kind='group') OR (src.kind='group' AND e.group_id=src.id AND n.kind='account')),'[]')) || CASE WHEN src.kind='group' AND ($2 OR $12) THEN jsonb_build_object('routing',(SELECT ` + canvasRoutingFields + ` FROM g WHERE g.id=src.id)) ELSE '{}'::jsonb END || CASE WHEN src.kind='group' AND $2 THEN jsonb_build_object('profit',(SELECT p.fields FROM group_profit p WHERE p.id=src.id)) ELSE '{}'::jsonb END FROM src`
	case "model-routing":
		if pr != nil && !globalGroups {
			return nil, canvasDenied()
		}
		stmt = ` SELECT ` + canvasRoutingFields + ` FROM g JOIN src ON src.id=g.id`
	case "profit":
		if pr != nil {
			return nil, canvasDenied()
		}
		stmt = ` SELECT p.fields FROM group_profit p JOIN src ON src.id=p.id`
	default:
		return nil, service.ErrCanvasInvalid
	}
	args := []any{string(encoded), pr == nil, q.Simple, q.Platform, q.Kind, q.ID, q.Q, q.Offset, q.Limit, q.FocusKind, q.FocusID, globalGroups}
	if q.Scene == "graph" || q.Scene == "export" {
		args = append(args, q.Scene == "export")
	}
	if q.Scene == "candidates" {
		batch := q.BatchSize
		if batch < 1 {
			batch = q.Limit
		}
		args = append(args, q.HasBatch, q.BatchOffset, batch)
	}
	rows, err := r.sql.QueryContext(ctx, canvasScope+stmt, args...)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrGroupNotFound
	}
	if err = rows.Scan(&result); err != nil {
		return nil, err
	}
	if q.Scene == "export" {
		var v struct{ Version string }
		if err = json.Unmarshal(result, &v); err != nil {
			return nil, err
		}
		if v.Version != q.Version {
			return nil, service.ErrCanvasConflict
		}
	}
	return result, rows.Err()
}
