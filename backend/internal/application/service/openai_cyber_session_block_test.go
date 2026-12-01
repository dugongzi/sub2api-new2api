package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newCyberBlockTestCtx(headers map[string]string, body string) (*gin.Context, []byte) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("POST", "/openai/v1/responses", strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.Request = req
	return c, []byte(body)
}

// TestCyberSessionBlockKey verifies F5a key derivation: explicit session signals
// only (header session_id/conversation_id or body prompt_cache_key), apiKey
// isolated, and EMPTY when no explicit signal (no content-derived fallback —
// "不退化" decision).
func TestCyberSessionBlockKey(t *testing.T) {
	c1, b1 := newCyberBlockTestCtx(map[string]string{"session_id": "sess-abc"}, `{}`)
	k1 := CyberSessionBlockKey(101, c1, b1)
	require.NotEmpty(t, k1)

	// Same session, different apiKey → different key (isolation).
	c2, b2 := newCyberBlockTestCtx(map[string]string{"session_id": "sess-abc"}, `{}`)
	require.NotEqual(t, k1, CyberSessionBlockKey(202, c2, b2))

	// Same session + same apiKey → stable key.
	c3, b3 := newCyberBlockTestCtx(map[string]string{"session_id": "sess-abc"}, `{}`)
	require.Equal(t, k1, CyberSessionBlockKey(101, c3, b3))

	// prompt_cache_key in body counts as explicit.
	c4, b4 := newCyberBlockTestCtx(nil, `{"prompt_cache_key":"pck-1"}`)
	require.NotEmpty(t, CyberSessionBlockKey(101, c4, b4))

	// No explicit signal → empty key → caller must skip blocking entirely.
	c5, b5 := newCyberBlockTestCtx(nil, `{"input":"hello world"}`)
	require.Empty(t, CyberSessionBlockKey(101, c5, b5))

	// conversation_id header counts as explicit; key is stable and non-empty.
	c6, b6 := newCyberBlockTestCtx(map[string]string{"conversation_id": "conv-xyz"}, `{}`)
	k6 := CyberSessionBlockKey(101, c6, b6)
	require.NotEmpty(t, k6)
	c6b, b6b := newCyberBlockTestCtx(map[string]string{"conversation_id": "conv-xyz"}, `{}`)
	require.Equal(t, k6, CyberSessionBlockKey(101, c6b, b6b), "conversation_id key must be stable")
}

// --- fakes ---

type fakeCyberBlockStore struct {
	blocked   map[string]bool
	lengths   map[int64][]int
	scopes    map[string]bool
	setCalls  int
	readCalls int
}

var _ CyberSessionBlockStore = (*fakeCyberBlockStore)(nil)

func (f *fakeCyberBlockStore) SetCyberSessionBlocked(_ context.Context, key string, _ time.Duration) error {
	f.setCalls++
	if f.blocked == nil {
		f.blocked = map[string]bool{}
	}
	f.blocked[key] = true
	return nil
}

func (f *fakeCyberBlockStore) SetCyberSessionBlockPlan(_ context.Context, block CyberSessionBlock, _ time.Duration) error {
	f.setCalls++
	if f.blocked == nil {
		f.blocked = map[string]bool{}
	}
	for _, key := range block.Keys {
		f.blocked[key] = true
	}
	if block.ScopeKey != "" {
		if f.scopes == nil {
			f.scopes = map[string]bool{}
		}
		f.scopes[block.ScopeKey] = true
		if f.lengths == nil {
			f.lengths = map[int64][]int{}
		}
		f.lengths[block.APIKeyID] = append(f.lengths[block.APIKeyID], block.TranscriptLengths...)
	}
	return nil
}

func (f *fakeCyberBlockStore) CyberSessionTranscriptLengths(_ context.Context, apiKeyID int64, scopeKey string) ([]int, error) {
	if !f.scopes[scopeKey] {
		return nil, nil
	}
	return append([]int(nil), f.lengths[apiKeyID]...), nil
}

func (f *fakeCyberBlockStore) FindCyberSessionBlocked(_ context.Context, keys []string) (string, error) {
	for _, key := range keys {
		if f.blocked[key] {
			return key, nil
		}
	}
	return "", nil
}

func (f *fakeCyberBlockStore) IsCyberSessionBlocked(_ context.Context, key string) (bool, error) {
	f.readCalls++
	return f.blocked[key], nil
}

// fakeSettingRepo is a minimal SettingRepository stub for unit tests.
// Only GetValue is exercised by GetCyberSessionBlockRuntime; all other methods
// panic so accidental calls are caught immediately.
type fakeSettingRepo struct {
	vals map[string]string
}

func (r *fakeSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.vals[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}
func (r *fakeSettingRepo) Get(_ context.Context, _ string) (*Setting, error) {
	panic("fakeSettingRepo.Get not implemented")
}
func (r *fakeSettingRepo) Set(_ context.Context, _, _ string) error {
	panic("fakeSettingRepo.Set not implemented")
}
func (r *fakeSettingRepo) GetMultiple(_ context.Context, _ []string) (map[string]string, error) {
	panic("fakeSettingRepo.GetMultiple not implemented")
}
func (r *fakeSettingRepo) SetMultiple(_ context.Context, _ map[string]string) error {
	panic("fakeSettingRepo.SetMultiple not implemented")
}
func (r *fakeSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	panic("fakeSettingRepo.GetAll not implemented")
}
func (r *fakeSettingRepo) Delete(_ context.Context, _ string) error {
	panic("fakeSettingRepo.Delete not implemented")
}

var _ SettingRepository = (*fakeSettingRepo)(nil)

// comboCacheAndStore implements both GatewayCache (no-op stubs) and
// CyberSessionBlockStore (delegates to fakeCyberBlockStore) so it can be
// injected as s.cache and successfully type-asserted to CyberSessionBlockStore.
type comboCacheAndStore struct {
	store fakeCyberBlockStore
}

var _ GatewayCache = (*comboCacheAndStore)(nil)
var _ CyberSessionBlockStore = (*comboCacheAndStore)(nil)

func (c *comboCacheAndStore) GetSessionAccountID(_ context.Context, _ int64, _ string) (int64, error) {
	return 0, errors.New("stub")
}
func (c *comboCacheAndStore) SetSessionAccountID(_ context.Context, _ int64, _ string, _ int64, _ time.Duration) error {
	return nil
}
func (c *comboCacheAndStore) RefreshSessionTTL(_ context.Context, _ int64, _ string, _ time.Duration) error {
	return nil
}
func (c *comboCacheAndStore) DeleteSessionAccountID(_ context.Context, _ int64, _ string) error {
	return nil
}
func (c *comboCacheAndStore) SetCyberSessionBlocked(ctx context.Context, key string, ttl time.Duration) error {
	return c.store.SetCyberSessionBlocked(ctx, key, ttl)
}
func (c *comboCacheAndStore) SetCyberSessionBlockPlan(ctx context.Context, block CyberSessionBlock, ttl time.Duration) error {
	return c.store.SetCyberSessionBlockPlan(ctx, block, ttl)
}
func (c *comboCacheAndStore) CyberSessionTranscriptLengths(ctx context.Context, apiKeyID int64, scopeKey string) ([]int, error) {
	return c.store.CyberSessionTranscriptLengths(ctx, apiKeyID, scopeKey)
}
func (c *comboCacheAndStore) FindCyberSessionBlocked(ctx context.Context, keys []string) (string, error) {
	return c.store.FindCyberSessionBlocked(ctx, keys)
}
func (c *comboCacheAndStore) IsCyberSessionBlocked(ctx context.Context, key string) (bool, error) {
	return c.store.IsCyberSessionBlocked(ctx, key)
}

// --- tests ---

// TestIsCyberSessionBlocked_EmptyKeyAndNilService covers the fail-open paths:
// empty key, nil service, store missing → always false / no panic.
func TestIsCyberSessionBlocked_EmptyKeyAndNilService(t *testing.T) {
	var nilSvc *OpenAIGatewayService
	require.False(t, nilSvc.IsCyberSessionBlocked(context.Background(), "k"))
	require.NotPanics(t, func() { nilSvc.MarkCyberSessionBlocked(context.Background(), "k") })

	svc := &OpenAIGatewayService{}
	require.False(t, svc.IsCyberSessionBlocked(context.Background(), ""))
	require.False(t, svc.IsCyberSessionBlocked(context.Background(), "k"), "no store + no settings → fail-open false")
}

// TestCyberSessionBlock_RoundTrip exercises the type-assertion success path:
// mark a session blocked via a combo cache+store, then confirm IsCyberSessionBlocked
// returns true, and an unrelated key returns false.
func TestCyberSessionBlock_RoundTrip(t *testing.T) {
	// SettingService with only settingRepo set — GetCyberSessionBlockRuntime needs
	// nothing else (cfg/proxyRepo/etc. are not touched by this code path).
	settingSvc := &SettingService{
		settingRepo: &fakeSettingRepo{
			vals: map[string]string{
				SettingKeyCyberSessionBlockEnabled:    "true",
				SettingKeyCyberSessionBlockTTLSeconds: "60",
			},
		},
	}

	combo := &comboCacheAndStore{}
	svc := &OpenAIGatewayService{
		cache:          combo,
		settingService: settingSvc,
	}

	ctx := context.Background()
	const testKey = "deadbeef1234"

	// Before marking: not blocked.
	require.False(t, svc.IsCyberSessionBlocked(ctx, testKey))

	// Mark as blocked.
	svc.MarkCyberSessionBlocked(ctx, testKey)

	// After marking: blocked.
	require.True(t, svc.IsCyberSessionBlocked(ctx, testKey))

	// Different key: still not blocked.
	require.False(t, svc.IsCyberSessionBlocked(ctx, "other-key"))
}

func TestFindCyberSessionBlockedForRequestUsesRecordedTranscriptLengths(t *testing.T) {
	settingSvc := &SettingService{settingRepo: &fakeSettingRepo{vals: map[string]string{
		SettingKeyCyberSessionBlockEnabled:    "true",
		SettingKeyCyberSessionBlockTTLSeconds: "60",
	}}}
	combo := &comboCacheAndStore{}
	svc := &OpenAIGatewayService{cache: combo, settingService: settingSvc}
	ctx := context.Background()

	hitBody := []byte(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"trigger"}]}`)
	hitCtx, _ := newCyberBlockTestCtx(nil, string(hitBody))
	hitCtx.Request.RemoteAddr = "203.0.113.44:12345"
	hitCtx.Request.Header.Set("User-Agent", "client/1.2.3")
	block := CyberSessionBlock{APIKeyID: 7, ScopeKey: CyberSessionScopeKey(7, "203.0.113.44", "client/1.2.3")}
	for _, transcript := range CyberSessionTranscriptBlocks(7, hitBody) {
		block.Keys = append(block.Keys, transcript.Key)
		block.TranscriptLengths = append(block.TranscriptLengths, transcript.Length)
	}
	svc.MarkCyberSessionBlockPlan(ctx, block)

	continuation := []byte(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"different trigger"},{"role":"assistant","content":"blocked"},{"role":"user","content":"continue"}]}`)
	matched := svc.FindCyberSessionBlockedForRequest(ctx, 7, hitCtx, continuation, "203.0.113.44", "client/1.2.3")
	require.Equal(t, block.Keys[1], matched, "the recorded prefix length must match after later turns are appended")

	unrelated := []byte(`{"messages":[{"role":"user","content":"other setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"different trigger"},{"role":"assistant","content":"blocked"},{"role":"user","content":"continue"}]}`)
	require.Empty(t, svc.FindCyberSessionBlockedForRequest(ctx, 7, hitCtx, unrelated, "203.0.113.44", "client/1.2.3"))
	require.Empty(t, svc.FindCyberSessionBlockedForRequest(ctx, 7, hitCtx, continuation, "198.51.100.5", "client/1.2.3"), "inactive source scope must not query transcript blocks")
}

func TestFindCyberSessionBlockedForRequestKeepsExplicitKeyWithoutTranscriptIndex(t *testing.T) {
	settingSvc := &SettingService{settingRepo: &fakeSettingRepo{vals: map[string]string{
		SettingKeyCyberSessionBlockEnabled:    "true",
		SettingKeyCyberSessionBlockTTLSeconds: "60",
	}}}
	combo := &comboCacheAndStore{}
	svc := &OpenAIGatewayService{cache: combo, settingService: settingSvc}
	ctx, body := newCyberBlockTestCtx(map[string]string{"session_id": "explicit"}, `{}`)
	key := CyberSessionExplicitBlockKey(7, ctx, body)
	svc.MarkCyberSessionBlockPlan(ctx, CyberSessionBlock{APIKeyID: 7, Keys: []string{key}})
	require.Equal(t, key, svc.FindCyberSessionBlockedForRequest(context.Background(), 7, ctx, body, "", ""))
}

type legacyCyberBlockCache struct {
	GatewayCache
	blocked map[string]bool
	writes  []string
}

var _ CyberSessionBlockStore = (*legacyCyberBlockCache)(nil)

func (c *legacyCyberBlockCache) SetCyberSessionBlocked(_ context.Context, key string, _ time.Duration) error {
	if c.blocked == nil {
		c.blocked = make(map[string]bool)
	}
	c.blocked[key] = true
	c.writes = append(c.writes, key)
	return nil
}
func (c *legacyCyberBlockCache) IsCyberSessionBlocked(_ context.Context, key string) (bool, error) {
	return c.blocked[key], nil
}

func TestCyberTranscriptExtensionPreservesLegacyExplicitStoreBehavior(t *testing.T) {
	settings := &SettingService{settingRepo: &fakeSettingRepo{vals: map[string]string{
		SettingKeyCyberSessionBlockEnabled:    "true",
		SettingKeyCyberSessionBlockTTLSeconds: "60",
	}}}
	legacy := &legacyCyberBlockCache{}
	gateway := &OpenAIGatewayService{cache: legacy, settingService: settings}
	ctx, body := newCyberBlockTestCtx(map[string]string{"session_id": "legacy-session"}, `{"input":"blocked"}`)
	explicit := CyberSessionExplicitBlockKey(7, ctx, body)
	transcript := CyberSessionTranscriptBlocks(7, body)[0].Key
	gateway.MarkCyberSessionBlockPlan(context.Background(), CyberSessionBlock{
		APIKeyID: 7, ExplicitKey: explicit, ScopeKey: CyberSessionScopeKey(7, "203.0.113.7", "client/1"),
		Keys: []string{explicit, transcript}, TranscriptLengths: []int{1},
	})
	require.Equal(t, []string{explicit}, legacy.writes, "legacy store must receive only its historical explicit key")
	require.Equal(t, explicit, gateway.FindCyberSessionBlockedForRequest(context.Background(), 7, ctx, body, "203.0.113.7", "client/1"))
	withoutExplicit, noExplicitBody := newCyberBlockTestCtx(nil, `{"input":"blocked"}`)
	require.Empty(t, gateway.FindCyberSessionBlockedForRequest(context.Background(), 7, withoutExplicit, noExplicitBody, "203.0.113.7", "client/1"), "legacy stores do not enable transcript-only lookup")
}

func TestCyberSessionBlockSwitchOffPreservesPassThroughAndSkipsCacheIO(t *testing.T) {
	store := &fakeCyberBlockStore{blocked: map[string]bool{"existing": true}}
	settings := &SettingService{settingRepo: &fakeSettingRepo{vals: map[string]string{
		SettingKeyCyberSessionBlockEnabled: "false",
	}}}
	combo := &comboCacheAndStore{store: *store}
	gateway := &OpenAIGatewayService{cache: combo, settingService: settings}
	ctx, body := newCyberBlockTestCtx(map[string]string{"session_id": "existing"}, `{"input":"blocked"}`)
	gateway.MarkCyberSessionBlockPlan(context.Background(), CyberSessionBlock{Keys: []string{"new"}})
	require.Empty(t, gateway.FindCyberSessionBlockedForRequest(context.Background(), 7, ctx, body, "", ""))
	require.Zero(t, combo.store.setCalls)
	require.Zero(t, combo.store.readCalls)
}

func TestFindCyberSessionBlockedForRequestMatchesLongRecordedPrefixOnly(t *testing.T) {
	settingSvc := &SettingService{settingRepo: &fakeSettingRepo{vals: map[string]string{
		SettingKeyCyberSessionBlockEnabled:    "true",
		SettingKeyCyberSessionBlockTTLSeconds: "60",
	}}}
	combo := &comboCacheAndStore{}
	svc := &OpenAIGatewayService{cache: combo, settingService: settingSvc}

	messages := make([]map[string]string, 300)
	for i := range messages {
		role := "user"
		if i == 1 {
			role = "assistant"
		}
		messages[i] = map[string]string{"role": role, "content": "history-" + strconv.Itoa(i)}
	}
	hitBody, err := json.Marshal(map[string]any{"prompt_cache_key": "hit-session", "messages": messages})
	require.NoError(t, err)
	hitCtx, _ := newCyberBlockTestCtx(nil, string(hitBody))
	hitCtx.Request.RemoteAddr = "203.0.113.44:12345"
	hitCtx.Request.Header.Set("User-Agent", "client/1.2.3")
	block := CyberSessionBlock{
		APIKeyID:    7,
		ExplicitKey: CyberSessionExplicitBlockKey(7, hitCtx, hitBody),
		ScopeKey:    CyberSessionScopeKey(7, "203.0.113.44", "client/1.2.3"),
	}
	block.Keys = append(block.Keys, block.ExplicitKey)
	for _, transcript := range CyberSessionTranscriptBlocks(7, hitBody) {
		block.Keys = append(block.Keys, transcript.Key)
		block.TranscriptLengths = append(block.TranscriptLengths, transcript.Length)
	}
	require.Equal(t, []int{300, 299}, block.TranscriptLengths)
	svc.MarkCyberSessionBlockPlan(context.Background(), block)

	continuationMessages := append([]map[string]string(nil), messages...)
	continuationMessages[299] = map[string]string{"role": "user", "content": "revised latest prompt"}
	continuationMessages = append(continuationMessages,
		map[string]string{"role": "assistant", "content": "blocked"},
		map[string]string{"role": "user", "content": "continue"},
	)
	continuation, err := json.Marshal(map[string]any{"prompt_cache_key": "different-session", "messages": continuationMessages})
	require.NoError(t, err)
	matched := svc.FindCyberSessionBlockedForRequest(context.Background(), 7, hitCtx, continuation, "203.0.113.44", "client/1.2.3")
	require.Equal(t, block.Keys[2], matched, "the exact 299-item prefix still blocks after a different explicit session ID and appended history")

	unrelatedMessages := append([]map[string]string(nil), continuationMessages...)
	unrelatedMessages[0] = map[string]string{"role": "user", "content": "unrelated long conversation"}
	unrelated, err := json.Marshal(map[string]any{"prompt_cache_key": "another-session", "messages": unrelatedMessages})
	require.NoError(t, err)
	require.Empty(t, svc.FindCyberSessionBlockedForRequest(context.Background(), 7, hitCtx, unrelated, "203.0.113.44", "client/1.2.3"), "long history and a matching source scope alone must not block")
}
