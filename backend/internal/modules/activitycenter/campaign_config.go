package activitycenter

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

func normalizeCampaign(c *Campaign) error {
	if c == nil {
		return ErrCampaignInputRequired
	}

	c.Title = strings.TrimSpace(c.Title)
	c.Subtitle = strings.TrimSpace(c.Subtitle)
	c.BannerURL = strings.TrimSpace(c.BannerURL)
	c.BannerHTML = strings.TrimSpace(c.BannerHTML)
	c.Type = strings.TrimSpace(c.Type)
	c.RefID = strings.TrimSpace(c.RefID)
	c.ConfigJSON = strings.TrimSpace(c.ConfigJSON)
	c.Status = strings.TrimSpace(c.Status)
	c.Content = strings.TrimSpace(c.Content)

	if c.Title == "" || len(c.Title) > 200 {
		return ErrCampaignTitleInvalid
	}
	if len(c.Subtitle) > 500 {
		return ErrCampaignSubtitleInvalid
	}
	if len(c.BannerURL) > 500 {
		return ErrCampaignBannerInvalid
	}
	if len(c.BannerHTML) > 20000 {
		return ErrCampaignBannerInvalid
	}
	if len(c.RefID) > 200 {
		return ErrCampaignRefInvalid
	}
	if c.ConfigJSON == "" {
		c.ConfigJSON = "{}"
	}
	if len(c.ConfigJSON) > 100000 || !json.Valid([]byte(c.ConfigJSON)) {
		return ErrCampaignConfigInvalid
	}
	if c.Type == "" {
		c.Type = CampaignTypeCustom
	}
	if !isValidCampaignType(c.Type) {
		return ErrCampaignTypeInvalid
	}
	if c.Status == "" {
		c.Status = CampaignStatusDraft
	}
	if !isValidCampaignStatus(c.Status) {
		return ErrCampaignStatusInvalid
	}
	if len(c.Content) > 50000 {
		return ErrCampaignContentInvalid
	}
	if c.SortOrder < 0 || c.SortOrder > 10000 {
		return ErrCampaignSortInvalid
	}
	if c.StartsAt != nil && c.EndsAt != nil && !c.StartsAt.Before(*c.EndsAt) {
		return ErrCampaignScheduleInvalid
	}
	if c.Type == CampaignTypeLottery {
		config, err := parseActivityConfig(c.ConfigJSON)
		if err != nil || validateLotteryConfig(config) != nil {
			return ErrCampaignConfigInvalid
		}
	}
	if c.Type == CampaignTypeInflate || c.Type == CampaignTypeRedeem {
		config, err := parseActivityConfig(c.ConfigJSON)
		if err != nil || validateInflateConfig(config) != nil {
			return ErrCampaignConfigInvalid
		}
	}
	if q := quotaFor(c); q != nil && (c.StartsAt == nil || c.EndsAt == nil || q.Since > c.StartsAt.Unix()) {
		return ErrCampaignScheduleInvalid
	}
	if c.Type == CampaignTypeCheckin {
		config, err := parseActivityConfig(c.ConfigJSON)
		if err != nil || validateCheckinConfig(config) != nil {
			return ErrCampaignConfigInvalid
		}
	}
	return nil
}

func validateInflateConfig(config *ActivityConfig) error {
	if config == nil {
		return ErrCampaignConfigInvalid
	}
	rule := config.Inflate
	if rule == nil {
		rule = config.Redeem
	}
	if rule == nil {
		return ErrCampaignConfigInvalid
	}
	minValue, err := strconv.ParseFloat(strings.TrimSpace(rule.MinValue), 64)
	if err != nil || math.IsNaN(minValue) || math.IsInf(minValue, 0) || minValue < 0 {
		return ErrCampaignConfigInvalid
	}
	maxValue, err := strconv.ParseFloat(strings.TrimSpace(rule.MaxValue), 64)
	if err != nil || math.IsNaN(maxValue) || math.IsInf(maxValue, 0) || maxValue < minValue {
		return ErrCampaignConfigInvalid
	}
	minPct, err := strconv.ParseFloat(strings.TrimSpace(rule.MinInflatePct), 64)
	if err != nil || math.IsNaN(minPct) || math.IsInf(minPct, 0) || minPct < 0 || minPct > 100 {
		return ErrCampaignConfigInvalid
	}
	maxPct, err := strconv.ParseFloat(strings.TrimSpace(rule.MaxInflatePct), 64)
	if err != nil || math.IsNaN(maxPct) || math.IsInf(maxPct, 0) || maxPct < minPct || maxPct > 100 {
		return ErrCampaignConfigInvalid
	}
	if rule.Quota != nil && (!rule.Quota.valid() || minPct < 0.01 || math.Abs(minPct*100-math.Round(minPct*100)) > 1e-8 || math.Abs(maxPct*100-math.Round(maxPct*100)) > 1e-8) {
		return ErrCampaignConfigInvalid
	}
	if rule.Priority < 0 {
		return ErrCampaignConfigInvalid
	}
	for _, groupID := range rule.RequiredGroupIDs {
		if groupID <= 0 {
			return ErrCampaignConfigInvalid
		}
	}
	return nil
}

func validateLotteryConfig(config *ActivityConfig) error {
	if config == nil || config.Lottery == nil || len(config.Lottery.Pools) == 0 {
		return ErrCampaignConfigInvalid
	}
	poolIDs := make(map[string]struct{}, len(config.Lottery.Pools))
	prizeIDs := make(map[string]struct{})
	allCodes := make(map[string]struct{})
	for _, pool := range config.Lottery.Pools {
		poolID := strings.TrimSpace(pool.ID)
		if poolID == "" || pool.DailyLimit < 0 || (pool.Minimum != "" && !rechargeAmount.MatchString(pool.Minimum)) {
			return ErrCampaignConfigInvalid
		}
		if _, exists := poolIDs[poolID]; exists {
			return ErrCampaignConfigInvalid
		}
		poolIDs[poolID] = struct{}{}
		if len(pool.Prizes) == 0 {
			return ErrCampaignConfigInvalid
		}
		hasWeightedPrize := false
		for _, prize := range pool.Prizes {
			prizeID := strings.TrimSpace(prize.ID)
			if prizeID == "" || strings.TrimSpace(prize.Label) == "" || prize.Weight < 0 {
				return ErrCampaignConfigInvalid
			}
			if _, exists := prizeIDs[prizeID]; exists {
				return ErrCampaignConfigInvalid
			}
			prizeIDs[prizeID] = struct{}{}
			if prize.AvailableCount != nil && *prize.AvailableCount < 0 {
				return ErrCampaignConfigInvalid
			}
			if prize.Weight > 0 {
				hasWeightedPrize = true
			}
			amount := strings.TrimSpace(prize.ValueAmount)
			switch prize.PrizeType {
			case "none":
			case "card":
				codes := normalizedPrizeCodes(prize.Codes)
				if len(codes) == 0 {
					return ErrCampaignConfigInvalid
				}
				for _, code := range codes {
					if _, exists := allCodes[code]; exists {
						return ErrCampaignConfigInvalid
					}
					allCodes[code] = struct{}{}
				}
			case "balance":
				value, err := strconv.ParseFloat(amount, 64)
				if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
					return ErrCampaignConfigInvalid
				}
			case "concurrency":
				value, err := strconv.Atoi(amount)
				if err != nil || value <= 0 {
					return ErrCampaignConfigInvalid
				}
			case "subscription":
				days, err := strconv.Atoi(amount)
				if err != nil || days <= 0 || prize.RewardGroupID == nil || *prize.RewardGroupID <= 0 {
					return ErrCampaignConfigInvalid
				}
			default:
				return ErrCampaignConfigInvalid
			}
		}
		if !hasWeightedPrize {
			return ErrCampaignConfigInvalid
		}
	}
	return nil
}

func normalizedPrizeCodes(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		code := strings.TrimSpace(value)
		if code == "" {
			continue
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out
}

func filterCampaignPoolsForUser(campaign *Campaign, groupIDs []int64) bool {
	if campaign == nil || campaign.Type != CampaignTypeLottery {
		return campaign != nil
	}
	config, err := parseActivityConfig(campaign.ConfigJSON)
	if err != nil || config.Lottery == nil {
		return false
	}
	groups := make(map[int64]struct{}, len(groupIDs))
	for _, groupID := range groupIDs {
		groups[groupID] = struct{}{}
	}
	filtered := make([]LotteryPool, 0, len(config.Lottery.Pools))
	for _, pool := range config.Lottery.Pools {
		if pool.Enabled != nil && !*pool.Enabled {
			continue
		}
		pool.CanDraw = len(pool.RequiredGroupIDs) == 0
		for _, required := range pool.RequiredGroupIDs {
			if _, ok := groups[required]; ok {
				pool.CanDraw = true
				break
			}
		}
		if pool.Minimum != "" {
			pool.CanDraw = meetsMinimum(campaign.Recharge.Total, pool.Minimum)
		}
		filtered = append(filtered, pool)
	}
	if len(filtered) == 0 {
		return false
	}
	config.Lottery.Pools = filtered
	raw, err := json.Marshal(config)
	if err != nil {
		return false
	}
	campaign.ConfigJSON = string(raw)
	return true
}

func validateCheckinConfig(config *ActivityConfig) error {
	if config == nil || config.Checkin == nil || len(config.Checkin.DailyRewards) == 0 {
		return ErrCampaignConfigInvalid
	}
	cycleDays := map[string]int{"weekly": 7, "biweekly": 14, "monthly": 30}
	if config.Checkin.CycleType == "" {
		config.Checkin.CycleType = "weekly"
	}
	maxDay, ok := cycleDays[config.Checkin.CycleType]
	if !ok || (config.Checkin.StreakMode != "" && config.Checkin.StreakMode != "reset_on_miss") {
		return ErrCampaignConfigInvalid
	}
	if _, err := checkinLocation(config.Checkin); err != nil {
		return ErrCampaignConfigInvalid
	}
	if len(config.Checkin.DailyRewards) != maxDay {
		return ErrCampaignConfigInvalid
	}
	for _, groupID := range config.Checkin.RequiredGroupIDs {
		if groupID <= 0 {
			return ErrCampaignConfigInvalid
		}
	}
	seen := make(map[int]struct{}, len(config.Checkin.DailyRewards))
	for _, reward := range config.Checkin.DailyRewards {
		if reward.Day < 1 || reward.Day > maxDay || reward.Value == "" {
			return ErrCampaignConfigInvalid
		}
		if _, exists := seen[reward.Day]; exists {
			return ErrCampaignConfigInvalid
		}
		seen[reward.Day] = struct{}{}
		switch reward.RewardType {
		case "balance":
			if value, err := strconv.ParseFloat(reward.Value, 64); err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
				return ErrCampaignConfigInvalid
			}
		case "concurrency":
			if value, err := strconv.Atoi(reward.Value); err != nil || value <= 0 {
				return ErrCampaignConfigInvalid
			}
		case "subscription":
			if days, err := strconv.Atoi(reward.Value); err != nil || days <= 0 || reward.RewardGroupID <= 0 {
				return ErrCampaignConfigInvalid
			}
		default:
			return ErrCampaignConfigInvalid
		}
	}
	return nil
}
