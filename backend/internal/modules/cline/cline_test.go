package cline

import "testing"

func TestWalletRateLimitKey(t *testing.T) {
	cases := map[string]string{
		"cline-pass/glm-5.3-flash": PassRateLimitKey,
		"cline-free/gpt-5.6":       "",
		"anthropic/claude-sonnet":  CreditsRateLimitKey,
		"":                         "",
	}
	for model, want := range cases {
		if got := WalletRateLimitKey(model); got != want {
			t.Fatalf("WalletRateLimitKey(%q) = %q, want %q", model, got, want)
		}
	}
}

func TestBalanceUSDPreservesFourDecimals(t *testing.T) {
	// 上游以百万分之一积分给出：1_234_567 -> 1.2346 美元。
	if got := BalanceUSD(1_234_567); got != 1.2346 {
		t.Fatalf("BalanceUSD = %v, want 1.2346", got)
	}
	if got := BalanceUSD(1_000_000); got != 1 {
		t.Fatalf("BalanceUSD = %v, want 1", got)
	}
}

func TestWindowName(t *testing.T) {
	for apiType, want := range map[string]string{
		"five_hour": "5h",
		"weekly":    "weekly",
		"monthly":   "monthly",
		"FIVE_HOUR": "5h",
	} {
		if got, ok := WindowName(apiType); !ok || got != want {
			t.Fatalf("WindowName(%q) = %q,%t want %q", apiType, got, ok, want)
		}
	}
	if _, ok := WindowName("daily"); ok {
		t.Fatal("unknown window should not resolve")
	}
}

func TestTiersParsesUsageLimits(t *testing.T) {
	used := 87.5
	var resp LimitsResponse
	resp.Limits = append(resp.Limits, struct {
		Type        string   `json:"type"`
		PercentUsed *float64 `json:"percentUsed"`
		ResetsAt    string   `json:"resetsAt"`
	}{Type: "five_hour", PercentUsed: &used, ResetsAt: "2026-11-24T10:00:00Z"})
	resp.Limits = append(resp.Limits, struct {
		Type        string   `json:"type"`
		PercentUsed *float64 `json:"percentUsed"`
		ResetsAt    string   `json:"resetsAt"`
	}{Type: "unknown", PercentUsed: &used})
	tiers := resp.Tiers()
	if len(tiers) != 1 {
		t.Fatalf("expected 1 tier, got %+v", tiers)
	}
	if tiers[0].Window != "5h" || tiers[0].UsedPercent != 87.5 || tiers[0].ResetAt != "2026-11-24T10:00:00Z" {
		t.Fatalf("unexpected tier: %+v", tiers[0])
	}
}

func TestParseErrorClassifiesCodesAndMessages(t *testing.T) {
	cases := []struct {
		body []byte
		kind ErrorKind
	}{
		{[]byte(`{"error":{"code":"insufficient_credits"}}`), CreditsExhausted},
		{[]byte(`{"error":{"code":"SPEND_LIMIT_EXCEEDED"}}`), SpendLimit},
		{[]byte(`{"error":{"details":{"code":"spend_limit_exceeded"}}}`), SpendLimit},
		{[]byte(`{"error":{"code":"inference_cap_error"}}`), InferenceCap},
		{[]byte(`{"error":{"message":"the user is not subscribed to required model plan"}}`), PassUnavailable},
		{[]byte(`{"error":{"message":"Free limit reached on model x, try again in 2h"}}`), FreeModelLimit},
		{[]byte(`{"error":{"message":"You have reached your weekly ClinePass limit. Please try again later."}}`), PassLimit},
		{[]byte(`{"error":{"code":"other"}}`), ErrorNone},
		{[]byte(`not json`), ErrorNone},
	}
	for _, tc := range cases {
		if kind, _ := ParseError(tc.body); kind != tc.kind {
			t.Fatalf("ParseError(%s) = %v, want %v", tc.body, kind, tc.kind)
		}
	}
}

func TestPassWindow(t *testing.T) {
	// 与源仓库一致：窗口仅按文案中的 week / month 关键字判定，未命中回落 5h。
	cases := map[string]string{
		"You have reached your weekly ClinePass limit. Please try again later.":  "weekly",
		"You have reached your monthly ClinePass limit. Please try again later.": "monthly",
		"You have reached your 5 hour ClinePass limit. Please try again later.":  "5h",
		"You have reached your 7 day ClinePass limit. Please try again later.":   "5h",
		"unrelated": "5h",
	}
	for body, want := range cases {
		if got := PassWindow([]byte(body)); got != want {
			t.Fatalf("PassWindow(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestErrorWallet(t *testing.T) {
	if got := ErrorWallet(PassLimit); got != PassRateLimitKey {
		t.Fatalf("PassLimit wallet = %q", got)
	}
	if got := ErrorWallet(CreditsExhausted); got != CreditsRateLimitKey {
		t.Fatalf("CreditsExhausted wallet = %q", got)
	}
	if got := ErrorWallet(FreeModelLimit); got != "" {
		t.Fatalf("FreeModelLimit should have no wallet, got %q", got)
	}
}

func TestIsOfficialHost(t *testing.T) {
	if !IsOfficialHost("https://api.cline.bot/api/v1/users/me") {
		t.Fatal("expected official host")
	}
	if IsOfficialHost("https://proxy.example/api") || IsOfficialHost("http://api.cline.bot") {
		t.Fatal("non-official host must be rejected")
	}
}
