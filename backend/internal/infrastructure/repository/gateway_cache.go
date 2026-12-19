package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	platformegress "github.com/DR-lin-eng/sub2api-no2api/internal/platform/egress"
	"github.com/redis/go-redis/v9"
)

const (
	stickySessionPrefix          = "sticky_session:"
	openAIWSSharedStateKeyPrefix = "openai:ws:state:"
	generatedImageURLKeyPrefix   = "openai:generated_image:"
	generatedImageRouteKeyPrefix = "openai:generated_image_route:"
	liveCallPrefix               = "live:call:"
)

var openAIWSGenerationAdvanceScript = redis.NewScript(`
local current = redis.call("GET", KEYS[1])
local expected = tonumber(ARGV[1])
local next = tonumber(ARGV[2])
local ttl = tonumber(ARGV[3])
if not expected or not next or not ttl then
  return -1
end
if not current then
  current = 0
else
  current = tonumber(current)
  if not current then
    return -1
  end
end
if current >= next then
  return current
end
if current ~= expected then
  return current
end
redis.call("SET", KEYS[1], ARGV[2], "EX", ttl)
return next
`)

type gatewayCache struct {
	rdb *redis.Client
}

func NewGatewayCache(rdb *redis.Client) service.GatewayCache {
	return &gatewayCache{rdb: rdb}
}

// buildSessionKey 构建 session key，包含 groupID 实现分组隔离
// 格式: sticky_session:{groupID}:{sessionHash}
func buildSessionKey(groupID int64, sessionHash string) string {
	return fmt.Sprintf("%s%d:%s", stickySessionPrefix, groupID, sessionHash)
}

func (c *gatewayCache) GetSessionAccountID(ctx context.Context, groupID int64, sessionHash string) (int64, error) {
	key := buildSessionKey(groupID, sessionHash)
	accountID, err := c.rdb.Get(ctx, key).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, service.ErrStickySessionNotFound
	}
	return accountID, err
}

func (c *gatewayCache) SetSessionAccountID(ctx context.Context, groupID int64, sessionHash string, accountID int64, ttl time.Duration) error {
	key := buildSessionKey(groupID, sessionHash)
	return c.rdb.Set(ctx, key, accountID, ttl).Err()
}

func (c *gatewayCache) RefreshSessionTTL(ctx context.Context, groupID int64, sessionHash string, ttl time.Duration) error {
	key := buildSessionKey(groupID, sessionHash)
	return c.rdb.Expire(ctx, key, ttl).Err()
}

// DeleteSessionAccountID 删除粘性会话与账号的绑定关系。
// 当检测到绑定的账号不可用（如状态错误、禁用、不可调度等）时调用，
// 以便下次请求能够重新选择可用账号。
//
// DeleteSessionAccountID removes the sticky session binding for the given session.
// Called when the bound account becomes unavailable (e.g., error status, disabled,
// or unschedulable), allowing subsequent requests to select a new available account.
func (c *gatewayCache) DeleteSessionAccountID(ctx context.Context, groupID int64, sessionHash string) error {
	key := buildSessionKey(groupID, sessionHash)
	return c.rdb.Del(ctx, key).Err()
}

var compareAndDeleteStickySessionScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)

var _ service.StickySessionCompareAndDeleteCache = (*gatewayCache)(nil)

// DeleteSessionAccountIDIfBound deletes the sticky binding only while it still
// points at accountID.
func (c *gatewayCache) DeleteSessionAccountIDIfBound(ctx context.Context, groupID int64, sessionHash string, accountID int64) (bool, error) {
	key := buildSessionKey(groupID, sessionHash)
	deleted, err := compareAndDeleteStickySessionScript.Run(ctx, c.rdb, []string{key}, strconv.FormatInt(accountID, 10)).Int64()
	if err != nil {
		return false, err
	}
	return deleted > 0, nil
}

func (c *gatewayCache) SetGeneratedImageURL(ctx context.Context, hash, rawURL string, ttl time.Duration) error {
	key := buildGeneratedImageURLKey(hash)
	if key == "" {
		return errors.New("generated image hash is required")
	}
	return c.rdb.Set(ctx, key, rawURL, ttl).Err()
}

func (c *gatewayCache) GetGeneratedImageURL(ctx context.Context, hash string) (string, bool, error) {
	key := buildGeneratedImageURLKey(hash)
	if key == "" {
		return "", false, nil
	}
	value, err := c.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func buildGeneratedImageURLKey(hash string) string {
	hash = strings.ToLower(strings.TrimSpace(hash))
	if hash == "" {
		return ""
	}
	return generatedImageURLKeyPrefix + hash
}

type generatedImageRouteValue struct {
	Route     platformegress.Route `json:"route"`
	AccountID int64                `json:"account_id"`
}

func (c *gatewayCache) SetGeneratedImageRoute(ctx context.Context, hash string, route platformegress.Route, accountID int64, ttl time.Duration) error {
	key := buildGeneratedImageRouteKey(hash)
	if key == "" {
		return errors.New("generated image hash is required")
	}
	value, err := json.Marshal(generatedImageRouteValue{Route: route, AccountID: accountID})
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

func (c *gatewayCache) GetGeneratedImageRoute(ctx context.Context, hash string) (platformegress.Route, int64, bool, error) {
	key := buildGeneratedImageRouteKey(hash)
	if key == "" {
		return platformegress.Route{}, 0, false, nil
	}
	value, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return platformegress.Route{}, 0, false, nil
	}
	if err != nil {
		return platformegress.Route{}, 0, false, err
	}
	var stored generatedImageRouteValue
	if err := json.Unmarshal(value, &stored); err != nil {
		return platformegress.Route{}, 0, false, err
	}
	return stored.Route, stored.AccountID, true, nil
}

func buildGeneratedImageRouteKey(hash string) string {
	hash = strings.ToLower(strings.TrimSpace(hash))
	if hash == "" {
		return ""
	}
	return generatedImageRouteKeyPrefix + hash
}

func (c *gatewayCache) SetOpenAIWSState(ctx context.Context, key, value string, ttl time.Duration) error {
	key = buildOpenAIWSSharedStateKey(key)
	if key == "" {
		return nil
	}
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

func (c *gatewayCache) GetOpenAIWSState(ctx context.Context, key string) (string, bool, error) {
	key = buildOpenAIWSSharedStateKey(key)
	if key == "" {
		return "", false, nil
	}
	value, err := c.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (c *gatewayCache) DeleteOpenAIWSState(ctx context.Context, key string) error {
	key = buildOpenAIWSSharedStateKey(key)
	if key == "" {
		return nil
	}
	return c.rdb.Del(ctx, key).Err()
}

// AdvanceOpenAIWSGeneration atomically advances a Codex Compact generation
// when the stored value still matches expected. Repeated completion callbacks
// therefore converge on one value instead of incrementing twice.
func (c *gatewayCache) AdvanceOpenAIWSGeneration(ctx context.Context, key string, expected, next uint64, ttl time.Duration) (uint64, error) {
	key = buildOpenAIWSSharedStateKey(key)
	if key == "" || next <= expected {
		return expected, nil
	}
	ttlSeconds := int64(ttl / time.Second)
	if ttlSeconds <= 0 {
		ttlSeconds = 1
	}
	value, err := openAIWSGenerationAdvanceScript.Run(
		ctx,
		c.rdb,
		[]string{key},
		strconv.FormatUint(expected, 10),
		strconv.FormatUint(next, 10),
		strconv.FormatInt(ttlSeconds, 10),
	).Int64()
	if err != nil {
		return 0, err
	}
	if value < 0 {
		return 0, fmt.Errorf("invalid Codex generation state for %q", key)
	}
	return uint64(value), nil
}

func buildOpenAIWSSharedStateKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	return openAIWSSharedStateKeyPrefix + key
}

var _ service.OpenAIWSSharedStateCache = (*gatewayCache)(nil)
var _ service.OpenAIWSAtomicGenerationCache = (*gatewayCache)(nil)
var _ service.GeneratedImageURLStore = (*gatewayCache)(nil)
var _ service.GeneratedImageRouteStore = (*gatewayCache)(nil)

// Compile-time assertion: gatewayCache must implement CyberSessionBlockStore.
var _ service.CyberSessionBlockStore = (*gatewayCache)(nil)
var _ service.CyberSessionBlockPlanStore = (*gatewayCache)(nil)
var _ service.LiveCallStore = (*gatewayCache)(nil)
var _ service.GeminiResponsesStateCache = (*gatewayCache)(nil)

const (
	geminiResponsesStatePrefix     = "gemini_responses_state:"
	geminiResponsesStateDefaultTTL = 24 * time.Hour
)

func (c *gatewayCache) SetGeminiResponsesState(ctx context.Context, responseID string, payload []byte, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return errors.New("gateway cache unavailable")
	}
	responseID = strings.TrimSpace(responseID)
	if responseID == "" || len(payload) == 0 {
		return nil
	}
	if ttl <= 0 {
		ttl = geminiResponsesStateDefaultTTL
	}
	return c.rdb.Set(ctx, geminiResponsesStatePrefix+responseID, payload, ttl).Err()
}

func (c *gatewayCache) GetGeminiResponsesState(ctx context.Context, responseID string) ([]byte, error) {
	if c == nil || c.rdb == nil {
		return nil, errors.New("gateway cache unavailable")
	}
	responseID = strings.TrimSpace(responseID)
	if responseID == "" {
		return nil, service.ErrGeminiResponsesStateNotFound
	}
	val, err := c.rdb.Get(ctx, geminiResponsesStatePrefix+responseID).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, service.ErrGeminiResponsesStateNotFound
		}
		return nil, err
	}
	return val, nil
}

const (
	cyberSessionBlockPrefix             = "cyber_session_block:"
	cyberSessionScopePrefix             = "cyber_session_scope:"
	cyberSessionTranscriptLengthsPrefix = "cyber_session_transcript_lengths:"
	cyberSessionRedisCommandMaxKeys     = 128
)

func cyberSessionTranscriptLengthsKey(apiKeyID int64) string {
	return cyberSessionTranscriptLengthsPrefix + strconv.FormatInt(apiKeyID, 10)
}

// SetCyberSessionBlocked writes exact blocks in bounded transactions. The
// transcript length index and coarse scope are activated only after all exact
// blocks have been stored.
func (c *gatewayCache) SetCyberSessionBlockPlan(ctx context.Context, block service.CyberSessionBlock, ttl time.Duration) error {
	if len(block.Keys) == 0 {
		return nil
	}
	exactKeys := make([]string, 0, cyberSessionRedisCommandMaxKeys)
	flush := func() error {
		if len(exactKeys) == 0 {
			return nil
		}
		pipe := c.rdb.TxPipeline()
		for _, key := range exactKeys {
			pipe.Set(ctx, cyberSessionBlockPrefix+key, "1", ttl)
		}
		_, err := pipe.Exec(ctx)
		exactKeys = exactKeys[:0]
		return err
	}
	for _, key := range block.Keys {
		if key != "" {
			exactKeys = append(exactKeys, key)
			if len(exactKeys) == cyberSessionRedisCommandMaxKeys {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	if block.ScopeKey == "" {
		return nil
	}
	pipe := c.rdb.TxPipeline()
	if len(block.TranscriptLengths) > 0 {
		lengthsKey := cyberSessionTranscriptLengthsKey(block.APIKeyID)
		members := make([]any, len(block.TranscriptLengths))
		for i, length := range block.TranscriptLengths {
			members[i] = length
		}
		pipe.SAdd(ctx, lengthsKey, members...)
		pipe.Expire(ctx, lengthsKey, ttl)
	}
	pipe.Set(ctx, cyberSessionScopePrefix+block.ScopeKey, "1", ttl)
	_, err := pipe.Exec(ctx)
	return err
}

// cyberSessionTranscriptLengthsScript reads the API-key length index only when
// the source scope is active, keeping inactive sources to one EXISTS.
var cyberSessionTranscriptLengthsScript = redis.NewScript(`
	if redis.call('EXISTS', KEYS[1]) == 0 then
		return {}
	end
	return redis.call('SMEMBERS', KEYS[2])
`)

func (c *gatewayCache) CyberSessionTranscriptLengths(ctx context.Context, apiKeyID int64, scopeKey string) ([]int, error) {
	if scopeKey == "" {
		return nil, nil
	}
	members, err := cyberSessionTranscriptLengthsScript.Run(ctx, c.rdb, []string{
		cyberSessionScopePrefix + scopeKey,
		cyberSessionTranscriptLengthsKey(apiKeyID),
	}).StringSlice()
	if err != nil {
		return nil, err
	}
	lengths := make([]int, 0, len(members))
	for _, member := range members {
		length, err := strconv.Atoi(member)
		if err != nil {
			return nil, fmt.Errorf("invalid cyber transcript length %q: %w", member, err)
		}
		lengths = append(lengths, length)
	}
	return lengths, nil
}

// SetCyberSessionBlocked preserves exact explicit-key writes for legacy callers.
func (c *gatewayCache) SetCyberSessionBlocked(ctx context.Context, key string, ttl time.Duration) error {
	return c.rdb.Set(ctx, cyberSessionBlockPrefix+key, "1", ttl).Err()
}

// IsCyberSessionBlocked preserves exact explicit-key lookup for legacy callers.
func (c *gatewayCache) IsCyberSessionBlocked(ctx context.Context, key string) (bool, error) {
	n, err := c.rdb.Exists(ctx, cyberSessionBlockPrefix+key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// FindCyberSessionBlocked checks bounded batches in caller order and stops at
// the first blocked key, preserving the earliest-match behavior.
func (c *gatewayCache) FindCyberSessionBlocked(ctx context.Context, keys []string) (string, error) {
	if len(keys) == 0 {
		return "", nil
	}
	for start := 0; start < len(keys); start += cyberSessionRedisCommandMaxKeys {
		end := start + cyberSessionRedisCommandMaxKeys
		if end > len(keys) {
			end = len(keys)
		}
		redisKeys := make([]string, end-start)
		for i, key := range keys[start:end] {
			redisKeys[i] = cyberSessionBlockPrefix + key
		}
		values, err := c.rdb.MGet(ctx, redisKeys...).Result()
		if err != nil {
			return "", err
		}
		for i, value := range values {
			if value != nil {
				return keys[start+i], nil
			}
		}
	}
	return "", nil
}

var claimLiveControllerScript = redis.NewScript(`
	local key = KEYS[1]
	local target = ARGV[1]
	local owner = ARGV[2]
	local current = redis.call('HGET', key, 'controller')
	if current == false or current == 'closed' then
		return 0
	end
	if target == 'observer' and current ~= 'pending' then
		return 0
	end
	if target == 'proxy' and current ~= 'pending' and current ~= 'observer' and
		(current ~= 'proxy' or redis.call('HGET', key, 'controller_owner') ~= owner) then
		return 0
	end
	redis.call('HSET', key, 'controller', target, 'controller_owner', owner)
	return 1
`)

var markLiveCallClosedScript = redis.NewScript(`
	local key = KEYS[1]
	if redis.call('EXISTS', key) == 0 then
		return 0
	end
	if redis.call('HGET', key, 'controller') == 'closed' then
		return 0
	end
	redis.call('HSET', key, 'controller', 'closed', 'controller_owner', '')
	redis.call('EXPIRE', key, ARGV[1])
	return 1
`)

var releaseLiveControllerScript = redis.NewScript(`
	local key = KEYS[1]
	if redis.call('HGET', key, 'controller') ~= 'proxy' or
		redis.call('HGET', key, 'controller_owner') ~= ARGV[1] then
		return 0
	end
	redis.call('HSET', key, 'controller', 'pending', 'controller_owner', '')
	return 1
`)

func liveCallKey(callHash string) string {
	return liveCallPrefix + callHash
}

func HashLiveCallID(callID string) string {
	sum := sha256.Sum256([]byte(callID))
	return hex.EncodeToString(sum[:])
}

func (c *gatewayCache) SaveLiveCall(ctx context.Context, record *service.LiveCallRecord, ttl time.Duration) error {
	if record == nil || record.CallHash == "" || record.CallID == "" {
		return fmt.Errorf("invalid live call record")
	}
	values := map[string]any{
		"call_id":          record.CallID,
		"account_id":       record.AccountID,
		"api_key_id":       record.APIKeyID,
		"user_id":          record.UserID,
		"group_id":         record.GroupID,
		"subscription_id":  record.SubscriptionID,
		"lease_id":         record.LeaseID,
		"model":            record.Model,
		"created_at":       record.CreatedAt.UnixMilli(),
		"expires_at":       record.ExpiresAt.UnixMilli(),
		"controller":       record.Controller,
		"controller_owner": record.ControllerOwner,
		"user_agent":       record.UserAgent,
		"ip_address":       record.IPAddress,
		"inbound_endpoint": record.InboundEndpoint,
		"attestation":      record.AttestationCiphertext,
		"codex_voice":      record.CodexVoice,
		"session_id":       record.SessionID,
		"thread_id":        record.ThreadID,
	}
	if err := encodeLiveBillingSnapshot(values, record); err != nil {
		return err
	}
	key := liveCallKey(record.CallHash)
	pipe := c.rdb.TxPipeline()
	pipe.HSet(ctx, key, values)
	if record.Billing != nil {
		// The invoice must survive call expiry and controller/node restarts.
		pipe.Persist(ctx, key)
		pipe.ZAdd(ctx, liveBillingPendingKey, redis.Z{Score: float64(record.ExpiresAt.UnixMilli()), Member: record.CallHash})
	} else {
		pipe.Expire(ctx, key, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (c *gatewayCache) GetLiveCall(ctx context.Context, callHash string) (*service.LiveCallRecord, error) {
	values, err := c.rdb.HGetAll(ctx, liveCallKey(callHash)).Result()
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, service.ErrLiveCallNotFound
	}
	parseInt := func(field string) int64 {
		value, _ := strconv.ParseInt(values[field], 10, 64)
		return value
	}
	createdAt := time.UnixMilli(parseInt("created_at"))
	expiresAt := time.UnixMilli(parseInt("expires_at"))
	record := &service.LiveCallRecord{
		CallID:                values["call_id"],
		CallHash:              callHash,
		AccountID:             parseInt("account_id"),
		APIKeyID:              parseInt("api_key_id"),
		UserID:                parseInt("user_id"),
		GroupID:               parseInt("group_id"),
		SubscriptionID:        parseInt("subscription_id"),
		LeaseID:               values["lease_id"],
		Model:                 values["model"],
		CreatedAt:             createdAt,
		ExpiresAt:             expiresAt,
		Controller:            values["controller"],
		ControllerOwner:       values["controller_owner"],
		UserAgent:             values["user_agent"],
		IPAddress:             values["ip_address"],
		InboundEndpoint:       values["inbound_endpoint"],
		AttestationCiphertext: values["attestation"],
		CodexVoice:            values["codex_voice"] == "1",
		SessionID:             values["session_id"],
		ThreadID:              values["thread_id"],
	}
	if err := decodeLiveBillingSnapshot(values, record); err != nil {
		return nil, err
	}
	return record, nil
}

func (c *gatewayCache) ClaimLiveController(ctx context.Context, callHash, controller, owner string) (bool, error) {
	result, err := claimLiveControllerScript.Run(ctx, c.rdb, []string{liveCallKey(callHash)}, controller, owner).Int()
	return result == 1, err
}

func (c *gatewayCache) GetLiveController(ctx context.Context, callHash string) (string, error) {
	value, err := c.rdb.HGet(ctx, liveCallKey(callHash), "controller").Result()
	if err == redis.Nil {
		return "", service.ErrLiveCallNotFound
	}
	return value, err
}

func (c *gatewayCache) ReleaseLiveController(ctx context.Context, callHash, owner string) (bool, error) {
	result, err := releaseLiveControllerScript.Run(ctx, c.rdb, []string{liveCallKey(callHash)}, owner).Int()
	return result == 1, err
}

func (c *gatewayCache) MarkLiveCallClosed(ctx context.Context, callHash string, ttl time.Duration) (bool, error) {
	result, err := markLiveCallClosedScript.Run(ctx, c.rdb, []string{liveCallKey(callHash)}, int64(ttl.Seconds())).Int()
	return result == 1, err
}

// compareAndBindStickySessionScript writes the served account unless another
// request rebound the key during the forward. ARGV[1] is the account, ARGV[2]
// the TTL in milliseconds and ARGV[3..] the accounts this request failed over
// from, which it may have written itself. A key already holding the account only
// gets its TTL refreshed; a missing key and one holding a replaceable account
// are written; any other value is left alone and 0 is returned.
var compareAndBindStickySessionScript = redis.NewScript(`
local current = redis.call('GET', KEYS[1])
if current == ARGV[1] then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
  return 1
end
if current == false then
  redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2])
  return 1
end
for i = 3, #ARGV do
  if current == ARGV[i] then
    redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2])
    return 1
  end
end
return 0
`)

func (c *gatewayCache) CompareAndBindSessionAccountID(ctx context.Context, groupID int64, sessionHash string, accountID int64, replaceableAccountIDs []int64, ttl time.Duration) (bool, error) {
	if c == nil || c.rdb == nil {
		return false, errors.New("gateway cache unavailable")
	}
	if strings.TrimSpace(sessionHash) == "" || ttl <= 0 {
		return false, errors.New("invalid sticky session bind")
	}
	// The bound values are stored as decimal strings (see SetSessionAccountID).
	args := make([]any, 0, 2+len(replaceableAccountIDs))
	args = append(args, strconv.FormatInt(accountID, 10), ttl.Milliseconds())
	for _, replaceableAccountID := range replaceableAccountIDs {
		args = append(args, strconv.FormatInt(replaceableAccountID, 10))
	}
	n, err := compareAndBindStickySessionScript.Run(
		ctx,
		c.rdb,
		[]string{buildSessionKey(groupID, sessionHash)},
		args...,
	).Int()
	return n == 1, err
}
