package repository

import (
	"context"
	"time"

	ac "github.com/DR-lin-eng/sub2api-no2api/internal/modules/activitycenter"
)

var _ ac.InflationStore = (*activityCenterRepository)(nil)

func (r *activityCenterRepository) LockRecharge(ctx context.Context, uid int64) error {
	var id int64
	return r.queryRow(ctx, "SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", uid).Scan(&id)
}
func (r *activityCenterRepository) InflationStats(ctx context.Context, c *ac.Campaign, q ac.InflationQuota, uid int64, search string, offset int) ([]ac.InflationStats, error) {
	since := time.Unix(q.Since, 0)
	if q.Since == 0 {
		err := r.queryRow(ctx, `SELECT coalesce(max(ends_at),to_timestamp(0)) FROM act_campaigns WHERE id<>$1 AND type IN ('inflate','redeem') AND status IN ('active','archived') AND ends_at<=$2`, c.ID, *c.StartsAt).Scan(&since)
		if err != nil {
			return nil, err
		}
	}
	rows, err := r.executor(ctx).QueryContext(ctx, `WITH selected AS (
 SELECT id,email,total_recharged FROM users WHERE deleted_at IS NULL AND ($1::bigint=0 OR id=$1)
 AND ($2::text='' OR id::text=$2 OR email ILIKE '%'||$2||'%') ORDER BY id LIMIT 100 OFFSET $3
 ) SELECT u.id,u.email,trim_scale(u.total_recharged),trim_scale(coalesce(e.principal,0)),trim_scale(coalesce(e.online,0)),trim_scale(coalesce(e.during,0)),
 trim_scale(coalesce(a.amount,0)),coalesce(a.chances,0),b.used,trim_scale(coalesce(b.bonus,0))
 FROM selected u CROSS JOIN LATERAL (
 SELECT sum(principal) principal,sum(principal) FILTER(WHERE online) online,sum(principal) FILTER(WHERE occurred_at >= $5) during
 FROM act_recharge_events WHERE user_id=u.id AND occurred_at >= $4 AND occurred_at < $6 AND ((online AND $7) OR (NOT online AND $8))
 ) e CROSS JOIN LATERAL (
 SELECT sum(amount) amount,sum(chances) chances FROM act_inflation_adjustments WHERE campaign_id=$9 AND user_id=u.id
 ) a CROSS JOIN LATERAL (
 SELECT count(*) used,sum((reward_payload_json->>'credited_amount')::numeric-(reward_payload_json->>'original_amount')::numeric) bonus
 FROM act_participation_records WHERE campaign_id=$9 AND user_id=u.id AND result_status='inflated'
 ) b ORDER BY u.id`, uid, search, offset, since, *c.StartsAt, *c.EndsAt, q.Online, q.Codes, c.ID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ac.InflationStats{}
	for rows.Next() {
		v := ac.InflationStats{Since: since}
		if err := rows.Scan(&v.UserID, &v.Email, &v.Total, &v.Principal, &v.Online, &v.During, &v.Adjustment, &v.Adjusted, &v.Used, &v.Bonus); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *activityCenterRepository) AdjustInflation(ctx context.Context, id, actor int64, v ac.InflationAdjustment) error {
	_, err := r.executor(ctx).ExecContext(ctx, `INSERT INTO act_inflation_adjustments(campaign_id,user_id,actor_id,chances,amount,reason) VALUES($1,$2,$3,$4,$5,$6)`, id, v.UserID, actor, v.Chances, v.Amount, v.Reason)
	return err
}
func (r *activityCenterRepository) InflationHistory(ctx context.Context, id, uid int64, start, end time.Time, offset int) ([]ac.InflationEvent, error) {
	rows, err := r.executor(ctx).QueryContext(ctx, `SELECT occurred_at,CASE WHEN online THEN 'online' ELSE 'code' END kind,trim_scale(principal),trim_scale(credited),0,0,'' FROM act_recharge_events WHERE user_id=$1 AND occurred_at>=$2 AND occurred_at<$3
 UNION ALL SELECT created_at,'adjust',trim_scale(amount),0,actor_id,chances,reason FROM act_inflation_adjustments WHERE campaign_id=$4 AND user_id=$1 ORDER BY 1 DESC LIMIT 100 OFFSET $5`, uid, start, end, id, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ac.InflationEvent{}
	for rows.Next() {
		var v ac.InflationEvent
		if err := rows.Scan(&v.At, &v.Kind, &v.Amount, &v.Credited, &v.Actor, &v.Chances, &v.Reason); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
