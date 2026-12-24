package activitycenter

import (
	"context"
	"regexp"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

// Amounts use the account ledger's decimal(20,8) precision throughout.
type RechargeProgress struct {
	Inflation *InflationStats `json:"inflation,omitempty"`
	Minimum   string          `json:"minimum"`
	Total     string          `json:"total"`
	Remaining string          `json:"remaining"`
	Eligible  bool            `json:"eligible"`
}
type CampaignMinimum struct {
	ID      int64   `json:"id"`
	Title   string  `json:"title,omitempty"`
	Minimum *string `json:"minimum"`
}
type RechargeRules struct {
	Revision  int64             `json:"revision"`
	Minimum   string            `json:"minimum"`
	Campaigns []CampaignMinimum `json:"campaigns"`
}
type RechargeRepository interface {
	RechargeProgress(context.Context, int64, []int64) (map[int64]RechargeProgress, error)
	RechargeRules(context.Context) (*RechargeRules, error)
	SaveRechargeRules(context.Context, RechargeRules) error
}

var rechargeAmount = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,8})?$`)
var ErrRechargeRulesChanged = infraerrors.Conflict("ACTIVITY_RULES_CHANGED", "Activity rules changed. Reopen settings and retry.")
var ErrRechargeRequired = infraerrors.Forbidden("ACTIVITY_RECHARGE_REQUIRED", "Cumulative recharge requirement has not been met")

func (s *Service) RechargeRules(ctx context.Context) (*RechargeRules, error) {
	return s.repo.RechargeRules(ctx)
}
func (s *Service) SaveRechargeRules(ctx context.Context, r RechargeRules) error {
	invalid := infraerrors.BadRequest("INVALID_ACTIVITY_RECHARGE_RULES", "Invalid recharge rules")
	if !rechargeAmount.MatchString(r.Minimum) || r.Revision < 0 {
		return invalid
	}
	seen := map[int64]bool{}
	for _, c := range r.Campaigns {
		if c.ID <= 0 || seen[c.ID] || (c.Minimum != nil && !rechargeAmount.MatchString(*c.Minimum)) {
			return invalid
		}
		seen[c.ID] = true
	}
	return s.repo.SaveRechargeRules(ctx, r)
}
func (s *Service) loadRecharge(ctx context.Context, userID int64, items []Campaign) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	progress, err := s.repo.RechargeProgress(ctx, userID, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Recharge = progress[items[i].ID]
		if err := s.populateQuota(ctx, &items[i], userID); err != nil {
			return err
		}
	}
	return nil
}
func (s *Service) checkRecharge(ctx context.Context, userID, id int64) error {
	progress, err := s.repo.RechargeProgress(ctx, userID, []int64{id})
	if err != nil {
		return err
	}
	if !progress[id].Eligible {
		return ErrRechargeRequired
	}
	return nil
}
