package commandcode

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNumberAcceptsNumberAndString(t *testing.T) {
	var payload struct {
		A Number `json:"a"`
		B Number `json:"b"`
		C Number `json:"c"`
	}
	if err := json.Unmarshal([]byte(`{"a":12.5,"b":"7.25","c":null}`), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if payload.A != 12.5 || payload.B != 7.25 || payload.C != 0 {
		t.Fatalf("unexpected numbers: %+v", payload)
	}
}

func TestTiersRequiresLimitedForRollingWindows(t *testing.T) {
	usage := &Usage{}
	usage.Credits.WindowLimits = WindowLimits{
		Limited:  false,
		FiveHour: &Window{Used: 50, Cap: 100, ResetAt: 1_700_000_000_000},
	}
	if tiers := usage.Tiers(); len(tiers) != 0 {
		t.Fatalf("expected no tiers when not limited, got %+v", tiers)
	}

	usage.Credits.WindowLimits.Limited = true
	usage.Credits.WindowLimits.Weekly = &Window{Used: 10, Cap: 0}
	tiers := usage.Tiers()
	if len(tiers) != 1 {
		t.Fatalf("expected only fiveHour tier, got %+v", tiers)
	}
	if tiers[0].Window != "5h" || tiers[0].UsedPercent != 50 {
		t.Fatalf("unexpected fiveHour tier: %+v", tiers[0])
	}
	want := time.UnixMilli(1_700_000_000_000).UTC().Format(time.RFC3339)
	if tiers[0].ResetAt != want {
		t.Fatalf("resetAt = %q, want %q", tiers[0].ResetAt, want)
	}
}

func TestTiersMonthlyUsesUsedPlusRemaining(t *testing.T) {
	used := Number(25)
	usage := &Usage{
		Credits:      CreditsPayload{Credits: &Credits{MonthlyCredits: 75}},
		Summary:      &SummaryPayload{TotalMonthlyCredits: &used},
		Subscription: &SubscriptionPayload{},
	}
	usage.Subscription.Data.CurrentPeriodEnd = "2026-12-01T00:00:00Z"
	tiers := usage.Tiers()
	if len(tiers) != 1 || tiers[0].Window != "monthly" {
		t.Fatalf("unexpected tiers: %+v", tiers)
	}
	if tiers[0].UsedPercent != 25 {
		t.Fatalf("monthly used percent = %v, want 25", tiers[0].UsedPercent)
	}
	if tiers[0].ResetAt != "2026-12-01T00:00:00Z" {
		t.Fatalf("monthly reset = %q", tiers[0].ResetAt)
	}

	// 缺 summary 时不产生月度窗口。
	usage.Summary = nil
	if tiers := usage.Tiers(); len(tiers) != 0 {
		t.Fatalf("expected no monthly tier without summary, got %+v", tiers)
	}
}

func TestPlanNameAndBalance(t *testing.T) {
	usage := &Usage{Credits: CreditsPayload{Credits: &Credits{
		MonthlyCredits: 1.23456, PurchasedCredits: 2, FreeCredits: 0.5,
	}}}
	usage.Subscription = &SubscriptionPayload{}
	usage.Subscription.Data.PlanID = "individual-goat"
	if got := usage.PlanName(); got != "GOAT" {
		t.Fatalf("plan name = %q, want GOAT", got)
	}
	if got := usage.Balance(); got != 3.7346 {
		t.Fatalf("balance = %v, want 3.7346", got)
	}
	usage.Subscription.Data.PlanID = "custom-plan"
	if got := usage.PlanName(); got != "custom-plan" {
		t.Fatalf("unknown plan should fall through, got %q", got)
	}
}

func TestMillisToRFC3339HandlesSecondsAndMillis(t *testing.T) {
	want := time.Unix(1_700_000_000, 0).UTC().Format(time.RFC3339)
	if got := MillisToRFC3339(1_700_000_000); got != want {
		t.Fatalf("seconds: got %q, want %q", got, want)
	}
	if got := MillisToRFC3339(1_700_000_000_000); got != want {
		t.Fatalf("millis: got %q, want %q", got, want)
	}
	if got := MillisToRFC3339(0); got != "" {
		t.Fatalf("zero should be empty, got %q", got)
	}
}
