package activitycenter

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type inflationOptionsKey struct{}
type InflationOptions struct{ Online, Skip bool }

func WithInflation(ctx context.Context, opt InflationOptions) context.Context {
	return context.WithValue(ctx, inflationOptionsKey{}, opt)
}

type InflationQuota struct {
	Step     string `json:"step"`
	Grant    int64  `json:"grant"`
	Limit    int64  `json:"limit"`
	BonusCap string `json:"bonus_cap"`
	Since    int64  `json:"since"`
	Online   bool   `json:"online"`
	Codes    bool   `json:"codes"`
	Freeze   bool   `json:"freeze"`
}
type InflationStats struct {
	UserID     int64     `json:"user_id"`
	Email      string    `json:"email,omitempty"`
	Total      string    `json:"total,omitempty"`
	Principal  string    `json:"principal"`
	Online     string    `json:"online"`
	During     string    `json:"during"`
	Adjustment string    `json:"adjustment"`
	Bonus      string    `json:"bonus"`
	Adjusted   int64     `json:"adjusted"`
	Used       int64     `json:"used"`
	Earned     int64     `json:"earned"`
	Available  int64     `json:"available"`
	Expired    int64     `json:"expired"`
	Remaining  string    `json:"remaining"`
	Since      time.Time `json:"since"`
}
type InflationAdjustment struct {
	UserID  int64  `json:"user_id"`
	Chances int64  `json:"chances"`
	Amount  string `json:"amount"`
	Reason  string `json:"reason"`
	Target  *int64 `json:"target,omitempty"`
}
type InflationEvent struct {
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`
	Amount   string    `json:"amount"`
	Credited string    `json:"credited"`
	Actor    int64     `json:"actor"`
	Chances  int64     `json:"chances"`
	Reason   string    `json:"reason"`
}
type InflationStore interface {
	LockRecharge(context.Context, int64) error
	InflationStats(context.Context, *Campaign, InflationQuota, int64, string, int) ([]InflationStats, error)
	AdjustInflation(context.Context, int64, int64, InflationAdjustment) error
	InflationHistory(context.Context, int64, int64, time.Time, time.Time, int) ([]InflationEvent, error)
}

func meetsMinimum(total, minimum string) bool {
	if minimum == "" {
		return true
	}
	t, e := decimal.NewFromString(total)
	m, err := decimal.NewFromString(minimum)
	return e == nil && err == nil && t.GreaterThanOrEqual(m)
}
func (q *InflationQuota) valid() bool {
	return rechargeAmount.MatchString(q.Step) && decimal.RequireFromString(q.Step).GreaterThanOrEqual(decimal.New(1, -2)) && q.Grant > 0 && q.Grant <= 10000 && q.Limit >= 0 && q.Limit <= 100000000 && (q.Online || q.Codes) && rechargeAmount.MatchString(q.BonusCap) && q.Since >= 0
}
func (q InflationQuota) calculate(row *InflationStats, expired bool) {
	step := decimal.RequireFromString(q.Step)
	amount := decimal.RequireFromString(row.Principal).Add(decimal.RequireFromString(row.Adjustment))
	if q.Freeze {
		amount = amount.Sub(decimal.RequireFromString(row.During))
	}
	amount = decimal.Max(decimal.Zero, amount)
	units, rem := amount.QuoRem(step, 0)
	earned := units.Mul(decimal.NewFromInt(q.Grant))
	row.Remaining = step.Sub(rem).String()
	if q.Limit > 0 && earned.GreaterThanOrEqual(decimal.NewFromInt(q.Limit)) {
		earned = decimal.NewFromInt(q.Limit)
		row.Remaining = "0"
	}
	row.Earned = decimal.Min(earned, decimal.NewFromInt(1<<53-1)).IntPart()
	row.Available = max(0, row.Earned+row.Adjusted-row.Used)
	if expired {
		row.Expired = row.Available
		row.Available = 0
		row.Remaining = "0"
	}
}
func quotaFor(c *Campaign) *InflationQuota {
	if c.Type != CampaignTypeInflate && c.Type != CampaignTypeRedeem {
		return nil
	}
	cfg, err := parseActivityConfig(c.ConfigJSON)
	if err != nil || validateInflateConfig(cfg) != nil {
		return nil
	}
	rule := cfg.Inflate
	if rule == nil {
		rule = cfg.Redeem
	}
	return rule.Quota
}
func (s *Service) stats(ctx context.Context, c *Campaign, uid int64, search string, offset int) ([]InflationStats, error) {
	q := quotaFor(c)
	store, ok := s.repo.(InflationStore)
	if q == nil || !ok || c.StartsAt == nil || c.EndsAt == nil || offset < 0 {
		return nil, ErrCampaignConfigInvalid
	}
	rows, err := store.InflationStats(ctx, c, *q, uid, search, offset)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		q.calculate(&rows[i], !time.Now().Before(*c.EndsAt) || c.Status == CampaignStatusArchived)
	}
	return rows, nil
}
func (s *Service) populateQuota(ctx context.Context, c *Campaign, uid int64) error {
	if quotaFor(c) == nil {
		return nil
	}
	rows, err := s.stats(ctx, c, uid, "", 0)
	if err != nil {
		return err
	}
	if len(rows) != 1 {
		return ErrCampaignNotEligible
	}
	rows[0].Email = ""
	c.Recharge.Inflation = &rows[0]
	return nil
}
func (s *Service) InflationReport(ctx context.Context, id, uid int64, search string, offset int) (any, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if uid == 0 {
		return s.stats(ctx, c, 0, strings.TrimSpace(search), offset)
	}
	rows, err := s.stats(ctx, c, uid, "", 0)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 || offset < 0 {
		return nil, ErrCampaignInputRequired
	}
	store, ok := s.repo.(InflationStore)
	if !ok {
		return nil, ErrCampaignConfigInvalid
	}
	return store.InflationHistory(ctx, id, uid, rows[0].Since, *c.EndsAt, offset)
}
func (s *Service) AdjustInflation(ctx context.Context, id, actor int64, changes []InflationAdjustment) error {
	if len(changes) == 0 || len(changes) > 200 {
		return ErrCampaignInputRequired
	}
	return s.repo.WithParticipationTx(ctx, id, func(tx context.Context) error {
		c, err := s.repo.GetByID(tx, id)
		if err != nil {
			return err
		}
		store, ok := s.repo.(InflationStore)
		if !ok || c.EndsAt == nil || !time.Now().Before(*c.EndsAt) || c.Status == CampaignStatusArchived {
			return ErrCampaignNotVisible
		}
		seen := map[int64]bool{}
		for _, v := range changes {
			v.Reason = strings.TrimSpace(v.Reason)
			if seen[v.UserID] || v.UserID <= 0 || v.Reason == "" || len(v.Reason) > 500 || !rechargeAmount.MatchString(strings.TrimPrefix(v.Amount, "-")) || v.Chances < -100000000 || v.Chances > 100000000 {
				return ErrCampaignInputRequired
			}
			seen[v.UserID] = true
			if err := store.LockRecharge(tx, v.UserID); err != nil {
				return err
			}
			rows, err := s.stats(tx, c, v.UserID, "", 0)
			if err != nil {
				return err
			}
			if len(rows) != 1 {
				return ErrCampaignNotEligible
			}
			row := rows[0]
			row.Adjustment = decimal.RequireFromString(row.Adjustment).Add(decimal.RequireFromString(v.Amount)).String()
			quotaFor(c).calculate(&row, false)
			if v.Target != nil {
				if *v.Target < 0 || *v.Target > 100000000 {
					return ErrCampaignInputRequired
				}
				v.Chances = *v.Target - row.Earned - row.Adjusted + row.Used
			}
			if row.Available+v.Chances < 0 {
				return ErrCampaignInputRequired
			}
			if err := store.AdjustInflation(tx, id, actor, v); err != nil {
				return err
			}
		}
		return nil
	})
}
