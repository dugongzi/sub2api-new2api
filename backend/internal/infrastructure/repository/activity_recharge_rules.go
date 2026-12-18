package repository

import (
	"context"
	"database/sql"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/activitycenter"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
)

func (r *activityCenterRepository) RechargeProgress(ctx context.Context, userID int64, ids []int64) (map[int64]activitycenter.RechargeProgress, error) {
	rows, err := r.executor(ctx).QueryContext(ctx, `SELECT id, trim_scale(minimum), trim_scale(total),
       trim_scale(greatest(minimum - total, 0)), total >= minimum OR minimum = 0
FROM (
    SELECT c.id, coalesce(c.recharge_minimum, p.minimum) AS minimum, u.total_recharged AS total
    FROM act_campaigns c
    CROSS JOIN act_recharge_policy p
    JOIN users u ON u.id = $1
    WHERE c.id = ANY($2)
) thresholds`, userID, pgsql.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[int64]activitycenter.RechargeProgress, len(ids))
	for rows.Next() {
		var id int64
		var p activitycenter.RechargeProgress
		if err := rows.Scan(&id, &p.Minimum, &p.Total, &p.Remaining, &p.Eligible); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}
func (r *activityCenterRepository) RechargeRules(ctx context.Context) (*activitycenter.RechargeRules, error) {
	rows, err := r.executor(ctx).QueryContext(ctx, `SELECT p.revision, trim_scale(p.minimum), c.id, c.title, trim_scale(c.recharge_minimum)
FROM act_recharge_policy p
LEFT JOIN act_campaigns c ON c.deleted_at IS NULL
ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rules := activitycenter.RechargeRules{Campaigns: []activitycenter.CampaignMinimum{}}
	for rows.Next() {
		var id sql.NullInt64
		var title sql.NullString
		var minimum *string
		if err := rows.Scan(&rules.Revision, &rules.Minimum, &id, &title, &minimum); err != nil {
			return nil, err
		}
		if id.Valid {
			rules.Campaigns = append(rules.Campaigns, activitycenter.CampaignMinimum{ID: id.Int64, Title: title.String, Minimum: minimum})
		}
	}
	return &rules, rows.Err()
}
func (r *activityCenterRepository) SaveRechargeRules(ctx context.Context, rules activitycenter.RechargeRules) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `UPDATE act_recharge_policy SET minimum=$1, revision=revision+1 WHERE revision=$2`, rules.Minimum, rules.Revision)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return activitycenter.ErrRechargeRulesChanged
	}
	for _, c := range rules.Campaigns {
		res, err := tx.ExecContext(ctx, `UPDATE act_campaigns SET recharge_minimum=$1 WHERE id=$2 AND deleted_at IS NULL`, c.Minimum, c.ID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n != 1 {
			return activitycenter.ErrRechargeRulesChanged
		}
	}
	return tx.Commit()
}
