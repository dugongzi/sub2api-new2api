package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ChannelMonitorRepository 渠道监控数据访问接口。
// 入参/返回的指针类型均使用 service 包的 ChannelMonitor 模型，
// repository 实现负责与 ent 模型互转，并保持 api_key_encrypted 字段为密文。
type ChannelMonitorRepository interface {
	// CRUD
	Create(ctx context.Context, m *ChannelMonitor) error
	GetByID(ctx context.Context, id int64) (*ChannelMonitor, error)
	Update(ctx context.Context, m *ChannelMonitor) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, params ChannelMonitorListParams) ([]*ChannelMonitor, int64, error)
	FindByDuplicateOperationID(ctx context.Context, operationID string) (*ChannelMonitor, error)

	// 调度器辅助
	ListEnabled(ctx context.Context) ([]*ChannelMonitor, error)
	MarkChecked(ctx context.Context, id int64, checkedAt time.Time) error
	ComputePassiveSamples(ctx context.Context, channelID, groupID *int64, provider string, models []string, startTime, endTime time.Time) ([]*ChannelMonitorPassiveSample, error)
	InsertHistoryBatch(ctx context.Context, rows []*ChannelMonitorHistoryRow) error
	DeleteHistoryBefore(ctx context.Context, before time.Time) (int64, error)

	// 历史记录
	ListHistory(ctx context.Context, monitorID int64, model string, limit int) ([]*ChannelMonitorHistoryEntry, error)

	// 用户视图聚合
	ListLatestPerModel(ctx context.Context, monitorID int64) ([]*ChannelMonitorLatest, error)
	ComputeAvailability(ctx context.Context, monitorID int64, windowDays int) ([]*ChannelMonitorAvailability, error)

	// 批量聚合（admin/user list 用，避免 N+1）
	ListLatestForMonitorIDs(ctx context.Context, ids []int64) (map[int64][]*ChannelMonitorLatest, error)
	ComputeAvailabilityForMonitors(ctx context.Context, ids []int64, windowDays int) (map[int64][]*ChannelMonitorAvailability, error)
	// ListRecentHistoryForMonitors 批量取多个 monitor 各自主模型（primaryModels[monitorID]）最近 perMonitorLimit 条历史。
	// 返回的 entry 已按 checked_at DESC 排序（最新在前），不含 message 字段。
	ListRecentHistoryForMonitors(ctx context.Context, ids []int64, primaryModels map[int64]string, perMonitorLimit int) (map[int64][]*ChannelMonitorHistoryEntry, error)

	// ---------- 聚合维护（OpsCleanupService 调用） ----------

	// UpsertDailyRollupsFor 把 targetDate 当天的明细按 (monitor_id, model, bucket_date)
	// 聚合到 channel_monitor_daily_rollups。targetDate 会被截断到日期；
	// 用 ON CONFLICT DO UPDATE 实现幂等回填，返回 upsert 影响的行数。
	UpsertDailyRollupsFor(ctx context.Context, targetDate time.Time) (int64, error)
	// DeleteRollupsBefore 软删 bucket_date < beforeDate 的聚合行，返回删除行数。
	DeleteRollupsBefore(ctx context.Context, beforeDate time.Time) (int64, error)
	// LoadAggregationWatermark 读 watermark（id=1）。
	// 返回 nil 表示从未聚合过；watermark 表本身预期已存在单行（migration 110 写入）。
	LoadAggregationWatermark(ctx context.Context) (*time.Time, error)
	// UpdateAggregationWatermark 写 watermark（UPSERT 到 id=1）。
	UpdateAggregationWatermark(ctx context.Context, date time.Time) error
}

// ChannelMonitorGroupRepository is the narrow group lookup dependency needed
// to validate group-targeted passive monitors.
type ChannelMonitorGroupRepository interface {
	GetByID(ctx context.Context, id int64) (*Group, error)
}

type ChannelMonitorManagedAPIKeyService interface {
	GetByID(ctx context.Context, id int64) (*APIKey, error)
	Create(ctx context.Context, userID int64, req CreateAPIKeyRequest) (*APIKey, error)
	Delete(ctx context.Context, id int64, userID int64) error
}

type ChannelMonitorModelSource interface {
	GetAvailableModelsWithError(ctx context.Context, groupID *int64, platform string) ([]string, error)
}

type ChannelMonitorModelSnapshotRepository interface {
	UpdateAllModelsSnapshot(ctx context.Context, monitorID int64, models []string) error
}

type ChannelMonitorManagedAPIKeyLocker interface {
	AcquireManagedAPIKeyLock(ctx context.Context, ownerID, groupID int64) (func(), error)
}

// ChannelMonitorService 渠道监控管理服务。
type ChannelMonitorService struct {
	policyReader    ChannelMonitorViewerPolicyReader
	rankingRepo     ChannelMonitorUserRankingRepository
	rankingCache    channelMonitorRankingCache
	quotaFetcher    *ChannelMonitorQuotaFetcher
	repo            ChannelMonitorRepository
	encryptor       SecretEncryptor
	channelRepo     ChannelRepository
	groupRepo       ChannelMonitorGroupRepository
	modelSource     ChannelMonitorModelSource
	boardKeySecret  string
	boardStatsCache channelMonitorBoardStatsCache
	// scheduler 由 wire 通过 SetScheduler 注入；CRUD 后调用对应钩子即时同步任务。
	// 测试或未注入场景下保持 nil，所有钩子调用变为 no-op。
	scheduler       MonitorScheduler
	managedOrigin   string
	apiKeyService   ChannelMonitorManagedAPIKeyService
	managedAPIKeyMu sync.Mutex
}

const maxChannelMonitorNameRunes = 100

// ChannelMonitorDuplicateOperationIDMetadataKey is stored in the existing
// extra_headers JSON column to avoid a schema migration. The colon makes it an
// invalid HTTP header name, and repository adapters remove it before exposing
// ExtraHeaders to the service layer.
const ChannelMonitorDuplicateOperationIDMetadataKey = "sub2api:duplicate_operation_id"

// NewChannelMonitorService 创建渠道监控服务实例。
func NewChannelMonitorService(repo ChannelMonitorRepository, encryptor SecretEncryptor, channelRepos ...ChannelRepository) *ChannelMonitorService {
	svc := &ChannelMonitorService{repo: repo, encryptor: encryptor}
	if len(channelRepos) > 0 {
		svc.channelRepo = channelRepos[0]
	}
	return svc
}

// SetGroupRepository injects the narrow group lookup used for passive-target
// validation. It remains optional so focused service tests can use lightweight
// repositories while production always injects it through wire.
func (s *ChannelMonitorService) SetGroupRepository(repo ChannelMonitorGroupRepository) {
	s.groupRepo = repo
}

func (s *ChannelMonitorService) SetManagedAPIKeyService(apiKeyService ChannelMonitorManagedAPIKeyService) {
	s.apiKeyService = apiKeyService
}

func (s *ChannelMonitorService) SetModelSource(source ChannelMonitorModelSource) {
	s.modelSource = source
}

// SetStatusBoardKeySecret configures the deployment secret used to derive
// opaque, stable status-board card keys.
func (s *ChannelMonitorService) SetStatusBoardKeySecret(secret string) {
	s.boardKeySecret = secret
}

func (s *ChannelMonitorService) acquireManagedAPIKeyLock(ctx context.Context, ownerID, groupID int64) (func(), error) {
	if ownerID <= 0 || groupID <= 0 {
		return nil, ErrChannelMonitorManagedAPIKeyGroupInvalid
	}
	s.managedAPIKeyMu.Lock()
	if locker, ok := s.repo.(ChannelMonitorManagedAPIKeyLocker); ok {
		release, err := locker.AcquireManagedAPIKeyLock(ctx, ownerID, groupID)
		if err != nil {
			s.managedAPIKeyMu.Unlock()
			return nil, fmt.Errorf("lock managed channel monitor API key: %w", err)
		}
		return func() { release(); s.managedAPIKeyMu.Unlock() }, nil
	}
	return s.managedAPIKeyMu.Unlock, nil
}

func (s *ChannelMonitorService) getOrCreateManagedAPIKey(ctx context.Context, ownerID int64, provider, endpoint, origin string, groupID int64) (*APIKey, bool, error) {
	if s.apiKeyService == nil || s.groupRepo == nil || ownerID <= 0 || groupID <= 0 {
		return nil, false, ErrChannelMonitorManagedAPIKeyUnavailable
	}
	if !sameMonitorOrigin(endpoint, origin) {
		return nil, false, ErrChannelMonitorManagedAPIKeyOriginMismatch
	}
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil || group.Status != StatusActive || group.Platform != provider {
		return nil, false, ErrChannelMonitorManagedAPIKeyGroupInvalid
	}

	// The caller holds the per-owner/group lock through monitor persistence so
	// concurrent requests cannot create duplicate keys before the first monitor row commits.
	for page := 1; ; page++ {
		items, total, err := s.repo.List(ctx, ChannelMonitorListParams{Page: page, PageSize: 200})
		if err != nil {
			return nil, false, fmt.Errorf("find managed channel monitor API key: %w", err)
		}
		for _, monitor := range items {
			if monitor.CreatedBy != ownerID || monitor.ManagedAPIKeyGroupID != groupID || monitor.ManagedAPIKeyID <= 0 || monitor.ManagedAPIKeyOwnerID != ownerID {
				continue
			}
			key, err := s.apiKeyService.GetByID(ctx, monitor.ManagedAPIKeyID)
			if err != nil {
				return nil, false, fmt.Errorf("load managed channel monitor API key: %w", err)
			}
			if key == nil || key.UserID != ownerID || key.Status != StatusActive || key.Key == "" || key.GroupID == nil || *key.GroupID != groupID {
				return nil, false, ErrChannelMonitorManagedAPIKeyUnavailable
			}
			return key, false, nil
		}
		if int64(page*200) >= total || len(items) == 0 {
			break
		}
	}

	groupIDCopy := groupID
	name := truncateMonitorName("check-" + group.Name)
	key, err := s.apiKeyService.Create(ctx, ownerID, CreateAPIKeyRequest{Name: name, GroupID: &groupIDCopy})
	if err != nil {
		return nil, false, fmt.Errorf("create managed channel monitor API key: %w", err)
	}
	if key == nil || key.ID <= 0 || key.Key == "" {
		return nil, false, ErrChannelMonitorManagedAPIKeyUnavailable
	}
	return key, true, nil
}

func normalizeTrustedMonitorOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func sameMonitorOrigin(endpoint, origin string) bool {
	endpointURL, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return false
	}
	originURL, err := url.Parse(strings.TrimSpace(origin))
	if err != nil {
		return false
	}
	if endpointURL.Scheme == "" || endpointURL.Hostname() == "" || originURL.Scheme == "" || originURL.Hostname() == "" {
		return false
	}
	if endpointURL.User != nil || originURL.User != nil || originURL.Path != "" && originURL.Path != "/" || originURL.RawQuery != "" || originURL.Fragment != "" {
		return false
	}
	return strings.EqualFold(endpointURL.Scheme, originURL.Scheme) && strings.EqualFold(endpointURL.Hostname(), originURL.Hostname()) && effectiveMonitorPort(endpointURL) == effectiveMonitorPort(originURL)
}

func effectiveMonitorPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	if strings.EqualFold(u.Scheme, "http") {
		return "80"
	}
	return ""
}

func truncateMonitorName(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) > maxChannelMonitorNameRunes {
		runes = runes[:maxChannelMonitorNameRunes]
	}
	return string(runes)
}

func managedAPIKeyID(key *APIKey) int64 {
	if key == nil {
		return 0
	}
	return key.ID
}

func managedAPIKeyGroupID(key *APIKey, groupID *int64) int64 {
	if key == nil || groupID == nil {
		return 0
	}
	return *groupID
}

func managedAPIKeyOwnerID(key *APIKey, ownerID int64) int64 {
	if key == nil {
		return 0
	}
	return ownerID
}

// ---------- CRUD ----------

// List 列表查询（支持 provider/enabled/search 过滤 + 分页）。
// 返回的 ChannelMonitor.APIKey 已解密为明文，handler 层负责脱敏。
func (s *ChannelMonitorService) List(ctx context.Context, params ChannelMonitorListParams) ([]*ChannelMonitor, int64, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 20
	}
	items, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list channel monitors: %w", err)
	}
	for _, it := range items {
		s.decryptInPlace(it)
	}
	return items, total, nil
}

// Get 查询单个监控（解密 API Key）。
func (s *ChannelMonitorService) Get(ctx context.Context, id int64) (*ChannelMonitor, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.decryptInPlace(m)
	return m, nil
}

// Create 创建监控（内部加密 api_key）。
func (s *ChannelMonitorService) Create(ctx context.Context, p ChannelMonitorCreateParams) (*ChannelMonitor, error) {
	p.CheckMode = defaultCheckMode(p.CheckMode)
	if p.CheckMode == MonitorCheckModeQuota && strings.TrimSpace(p.PrimaryModel) == "" {
		p.PrimaryModel = MonitorDefaultQuotaModel
	}
	if err := s.validateLinkedQuotaAccount(ctx, p.Provider, p.CheckMode, p.AccountID); err != nil {
		return nil, err
	}

	if err := validateCreateParams(p); err != nil {
		return nil, err
	}
	if err := s.validatePassiveTarget(ctx, defaultMonitorMode(p.MonitorMode), p.Provider, p.ChannelID, p.GroupID); err != nil {
		return nil, err
	}
	if err := validateBodyModeForProtocol(p.Provider, p.APIMode, p.BodyOverrideMode, p.BodyOverride); err != nil {
		return nil, err
	}
	if err := validateExtraHeaders(p.ExtraHeaders); err != nil {
		return nil, err
	}
	var managedKey *APIKey
	managedKeyCreated := false
	if p.ManagedAPIKeyGroupID != nil {
		if defaultMonitorMode(p.MonitorMode) != MonitorModeActive || strings.TrimSpace(p.APIKey) != "" {
			return nil, ErrChannelMonitorManagedAPIKeyGroupInvalid
		}
		releaseManagedKeyLock, lockErr := s.acquireManagedAPIKeyLock(ctx, p.CreatedBy, *p.ManagedAPIKeyGroupID)
		if lockErr != nil {
			return nil, lockErr
		}
		defer releaseManagedKeyLock()
		var err error
		managedKey, managedKeyCreated, err = s.getOrCreateManagedAPIKey(ctx, p.CreatedBy, p.Provider, p.Endpoint, s.managedOrigin, *p.ManagedAPIKeyGroupID)
		if err != nil {
			return nil, err
		}
		p.APIKey = managedKey.Key
	}
	rollbackManagedKey := func() {
		if managedKeyCreated && managedKey != nil {
			rollbackCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.apiKeyService.Delete(rollbackCtx, managedKey.ID, p.CreatedBy); err != nil {
				slog.Error("channel_monitor: failed to roll back generated API key", "key_id", managedKey.ID, "error", err)
			}
		}
	}
	encrypted := ""
	if strings.TrimSpace(p.APIKey) != "" {
		var err error
		encrypted, err = s.encryptor.Encrypt(strings.TrimSpace(p.APIKey))
		if err != nil {
			rollbackManagedKey()
			return nil, fmt.Errorf("encrypt api key: %w", err)
		}
	}
	m := &ChannelMonitor{
		CheckMode: p.CheckMode, AccountID: cloneInt64Pointer(p.AccountID),
		ManagedAPIKeyID:      managedAPIKeyID(managedKey),
		ManagedAPIKeyGroupID: managedAPIKeyGroupID(managedKey, p.ManagedAPIKeyGroupID),
		ManagedAPIKeyOwnerID: managedAPIKeyOwnerID(managedKey, p.CreatedBy),
		AllModels:            p.AllModels && defaultMonitorMode(p.MonitorMode) == MonitorModePassive,
		Name:                 strings.TrimSpace(p.Name),
		Provider:             p.Provider,
		MonitorMode:          defaultMonitorMode(p.MonitorMode),
		ChannelID:            cloneInt64Pointer(p.ChannelID),
		GroupID:              cloneInt64Pointer(p.GroupID),
		APIMode:              defaultAPIModeForProvider(p.Provider, p.APIMode),
		Endpoint:             normalizeEndpoint(p.Endpoint),
		APIKey:               encrypted, // 注意：传入 repository 时该字段为密文
		PrimaryModel:         normalizeMonitorPrimaryModel(p.Provider, p.PrimaryModel),
		ExtraModels:          normalizeModels(p.ExtraModels),
		GroupName:            strings.TrimSpace(p.GroupName),
		Enabled:              p.Enabled,
		IntervalSeconds:      p.IntervalSeconds,
		JitterSeconds:        p.JitterSeconds,
		CreatedBy:            p.CreatedBy,
		TemplateID:           p.TemplateID,
		ExtraHeaders:         emptyHeadersIfNil(p.ExtraHeaders),
		BodyOverrideMode:     defaultBodyMode(p.BodyOverrideMode),
		BodyOverride:         p.BodyOverride,
		StreamEnabled:        p.StreamEnabled,
	}
	if err := s.repo.Create(ctx, m); err != nil {
		rollbackManagedKey()
		return nil, fmt.Errorf("create channel monitor: %w", err)
	}
	// 不再调 s.Get 重走解密链：已知刚加密的明文，直接构造响应。
	// 这样可避免 SecretEncryptor 解密失败时 APIKey 被静默清空的问题（见 Fix 4）。
	m.APIKey = strings.TrimSpace(p.APIKey)
	if s.scheduler != nil {
		s.scheduler.Schedule(m)
	}
	return m, nil
}

// Duplicate creates an independent, disabled copy of an existing monitor.
// The API key stays server-side: it is decrypted only long enough to encrypt a
// fresh ciphertext for the new row. Runtime state and history are not copied.
func (s *ChannelMonitorService) Duplicate(
	ctx context.Context,
	id, createdBy int64,
	actorScope, operationKey string,
) (*ChannelMonitor, error) {
	operationID := duplicateChannelMonitorOperationID(id, actorScope, operationKey)
	existing, err := s.RecoverDuplicate(ctx, id, actorScope, operationKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	source, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	plainAPIKey, err := s.decryptAPIKeyForDuplicate(source)
	if err != nil {
		return nil, err
	}
	encryptedAPIKey := ""
	if plainAPIKey != "" {
		encryptedAPIKey, err = s.encryptor.Encrypt(plainAPIKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt duplicate channel monitor api key: %w", err)
		}
	}
	bodyOverride, err := cloneChannelMonitorJSONMap(source.BodyOverride)
	if err != nil {
		return nil, fmt.Errorf("clone duplicate channel monitor body override: %w", err)
	}

	duplicate := &ChannelMonitor{
		CheckMode: source.CheckMode, AccountID: cloneInt64Pointer(source.AccountID),
		Name:                 duplicateChannelMonitorName(source.Name),
		Provider:             source.Provider,
		MonitorMode:          defaultMonitorMode(source.MonitorMode),
		ChannelID:            cloneInt64Pointer(source.ChannelID),
		GroupID:              cloneInt64Pointer(source.GroupID),
		APIMode:              source.APIMode,
		Endpoint:             source.Endpoint,
		APIKey:               encryptedAPIKey,
		PrimaryModel:         source.PrimaryModel,
		ExtraModels:          append([]string{}, source.ExtraModels...),
		GroupName:            source.GroupName,
		Enabled:              false,
		IntervalSeconds:      source.IntervalSeconds,
		JitterSeconds:        source.JitterSeconds,
		CreatedBy:            createdBy,
		TemplateID:           cloneInt64Pointer(source.TemplateID),
		ExtraHeaders:         cloneChannelMonitorHeaders(source.ExtraHeaders),
		BodyOverrideMode:     source.BodyOverrideMode,
		BodyOverride:         bodyOverride,
		StreamEnabled:        source.StreamEnabled,
		ManagedAPIKeyID:      source.ManagedAPIKeyID,
		ManagedAPIKeyGroupID: source.ManagedAPIKeyGroupID,
		ManagedAPIKeyOwnerID: source.ManagedAPIKeyOwnerID,
		AllModels:            source.AllModels,
		AllModelsSnapshot:    append([]string(nil), source.AllModelsSnapshot...),
		DuplicateOperationID: operationID,
	}
	if err := s.repo.Create(ctx, duplicate); err != nil {
		return nil, fmt.Errorf("duplicate channel monitor: %w", err)
	}

	// Match Create/Update response semantics: repository receives ciphertext,
	// while handlers receive plaintext only so they can return the masked form.
	duplicate.APIKey = plainAPIKey
	return duplicate, nil
}

// RecoverDuplicate performs a read-only lookup for a duplicate that was
// already committed for the same actor, source monitor, and idempotency key.
// It deliberately never repeats the create side effect.
func (s *ChannelMonitorService) RecoverDuplicate(
	ctx context.Context,
	id int64,
	actorScope, operationKey string,
) (*ChannelMonitor, error) {
	operationID := duplicateChannelMonitorOperationID(id, actorScope, operationKey)
	if operationID == "" {
		return nil, nil
	}
	monitor, err := s.repo.FindByDuplicateOperationID(ctx, operationID)
	if err != nil {
		return nil, fmt.Errorf("find duplicate channel monitor operation: %w", err)
	}
	if monitor == nil {
		return nil, nil
	}
	s.decryptInPlace(monitor)
	return monitor, nil
}

func duplicateChannelMonitorOperationID(sourceID int64, actorScope, operationKey string) string {
	operationKey = strings.TrimSpace(operationKey)
	if operationKey == "" {
		return ""
	}
	actorScope = strings.TrimSpace(actorScope)
	if actorScope == "" {
		actorScope = "admin:0"
	}
	payload := "admin.channel_monitors.duplicate\x00" + actorScope + "\x00" + strconv.FormatInt(sourceID, 10) + "\x00" + operationKey
	digest := sha256.Sum256([]byte(payload))
	return fmt.Sprintf("%x", digest)
}

func (s *ChannelMonitorService) decryptAPIKeyForDuplicate(source *ChannelMonitor) (string, error) {
	if source == nil {
		return "", ErrChannelMonitorAPIKeyDecryptFailed
	}
	if strings.TrimSpace(source.APIKey) == "" {
		if defaultMonitorMode(source.MonitorMode) == MonitorModePassive {
			return "", nil
		}
		return "", ErrChannelMonitorAPIKeyDecryptFailed
	}
	plain, err := s.encryptor.Decrypt(source.APIKey)
	if err != nil || strings.TrimSpace(plain) == "" {
		slog.Warn("channel_monitor: decrypt api key for duplicate failed",
			"monitor_id", source.ID, "error", err)
		return "", ErrChannelMonitorAPIKeyDecryptFailed
	}
	return plain, nil
}

func duplicateChannelMonitorName(sourceName string) string {
	const suffix = " (Copy)"
	nameRunes := []rune(strings.TrimSpace(sourceName))
	maxBaseRunes := maxChannelMonitorNameRunes - len([]rune(suffix))
	if len(nameRunes) > maxBaseRunes {
		nameRunes = nameRunes[:maxBaseRunes]
	}
	return string(nameRunes) + suffix
}

func cloneInt64Pointer(value *int64) *int64 {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func cloneChannelMonitorHeaders(source map[string]string) map[string]string {
	if source == nil {
		return map[string]string{}
	}
	cloned := make(map[string]string, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

func cloneChannelMonitorJSONMap(source map[string]any) (map[string]any, error) {
	if source == nil {
		return nil, nil
	}
	payload, err := json.Marshal(source)
	if err != nil {
		return nil, err
	}
	cloned := make(map[string]any, len(source))
	if err := json.Unmarshal(payload, &cloned); err != nil {
		return nil, err
	}
	return cloned, nil
}

// validateCreateParams 把 Create 入参的所有校验聚拢为一个函数，避免 Create 主体超过 30 行。
func validateCreateParams(p ChannelMonitorCreateParams) error {
	mode := defaultMonitorMode(p.MonitorMode)
	if err := validateMonitorMode(mode); err != nil {
		return err
	}
	if err := validateProvider(p.Provider); err != nil {
		return err
	}
	if err := validateAPIMode(p.Provider, p.APIMode); err != nil {
		return err
	}
	if err := validateInterval(p.IntervalSeconds); err != nil {
		return err
	}
	if err := validateJitter(p.JitterSeconds, p.IntervalSeconds); err != nil {
		return err
	}
	if normalizeMonitorPrimaryModel(p.Provider, p.PrimaryModel) == "" {
		return ErrChannelMonitorMissingPrimaryModel
	}
	if mode == MonitorModePassive {
		return validatePassiveTargetIDs(p.ChannelID, p.GroupID)
	}
	if err := validateCheckMode(p.Provider, p.CheckMode); err != nil {
		return err
	}
	if defaultCheckMode(p.CheckMode) == MonitorCheckModeQuota {
		return nil
	}
	if err := validateEndpoint(p.Endpoint); err != nil {
		return err
	}
	return validateActiveMonitorAPIKey(p)
}

func validateActiveMonitorAPIKey(p ChannelMonitorCreateParams) error {
	if strings.TrimSpace(p.APIKey) == "" && p.ManagedAPIKeyGroupID == nil {
		return ErrChannelMonitorMissingAPIKey
	}
	return nil
}

// Update 更新监控。APIKey 字段：nil 或空字符串 = 不修改；非空 = 加密后覆盖。
func (s *ChannelMonitorService) Update(ctx context.Context, id int64, p ChannelMonitorUpdateParams) (*ChannelMonitor, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := applyMonitorUpdate(existing, p); err != nil {
		return nil, err
	}

	oldManagedKeyID, oldManagedKeyOwnerID := existing.ManagedAPIKeyID, existing.ManagedAPIKeyOwnerID
	oldProvider := existing.Provider
	apiKeyInput := p.APIKey
	if defaultMonitorMode(existing.MonitorMode) == MonitorModePassive {
		apiKeyInput = nil
	}
	newPlainAPIKey, apiKeyUpdated, err := s.applyAPIKeyUpdate(existing, apiKeyInput)
	if err != nil {
		return nil, err
	}
	if apiKeyUpdated {
		existing.ManagedAPIKeyID, existing.ManagedAPIKeyGroupID, existing.ManagedAPIKeyOwnerID = 0, 0, 0
	}
	if existing.ManagedAPIKeyID > 0 && defaultMonitorMode(existing.MonitorMode) == MonitorModeActive && p.Provider != nil && *p.Provider != oldProvider {
		return nil, ErrChannelMonitorManagedAPIKeyGroupInvalid
	}
	if existing.ManagedAPIKeyID > 0 && defaultMonitorMode(existing.MonitorMode) == MonitorModeActive && !sameMonitorOrigin(existing.Endpoint, s.managedOrigin) {
		return nil, ErrChannelMonitorManagedAPIKeyOriginMismatch
	}
	if defaultMonitorMode(existing.MonitorMode) == MonitorModePassive {
		existing.ManagedAPIKeyID, existing.ManagedAPIKeyGroupID, existing.ManagedAPIKeyOwnerID = 0, 0, 0
		existing.APIKey = ""
	}
	if err := s.validateMonitorForUpdate(ctx, existing); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("update channel monitor: %w", err)
	}

	// 不再调 s.Get 重走解密链：避免二次解密带来的"密文被静默清空"风险（与 Create 一致）。
	if apiKeyUpdated {
		existing.APIKey = newPlainAPIKey
		existing.ManagedAPIKeyID, existing.ManagedAPIKeyGroupID, existing.ManagedAPIKeyOwnerID = 0, 0, 0
		if oldManagedKeyID > 0 {
			s.deleteManagedAPIKeyIfUnreferenced(ctx, oldManagedKeyID, oldManagedKeyOwnerID, existing.ID)
		}
	} else if defaultMonitorMode(existing.MonitorMode) == MonitorModePassive {
		existing.APIKey = ""
		if oldManagedKeyID > 0 {
			s.deleteManagedAPIKeyIfUnreferenced(ctx, oldManagedKeyID, oldManagedKeyOwnerID, existing.ID)
		}
	} else {
		s.decryptInPlace(existing)
	}
	if s.scheduler != nil {
		// Schedule 内部根据 Enabled 自动选择 Unschedule 或重建任务，
		// IntervalSeconds 变化也会被自然吸收（旧 task 取消 + 新 task 用新 interval）。
		s.scheduler.Schedule(existing)
	}
	return existing, nil
}

// applyAPIKeyUpdate 处理 Update 中的 APIKey 字段：
//   - 入参 raw 为 nil 或空白：不修改 existing.APIKey（仍为密文），返回 updated=false
//   - 非空：加密后写入 existing.APIKey；同时把明文返回给调用方，
//     供写库成功后塞回 existing 避免把密文吐回客户端
func (s *ChannelMonitorService) applyAPIKeyUpdate(existing *ChannelMonitor, raw *string) (plain string, updated bool, err error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return "", false, nil
	}
	plain = strings.TrimSpace(*raw)
	encrypted, encErr := s.encryptor.Encrypt(plain)
	if encErr != nil {
		return "", false, fmt.Errorf("encrypt api key: %w", encErr)
	}
	existing.APIKey = encrypted
	return plain, true, nil
}

// Delete 删除监控（历史通过外键 CASCADE 自动清理）。
func (s *ChannelMonitorService) Delete(ctx context.Context, id int64) error {
	monitor, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete channel monitor: %w", err)
	}
	if monitor.ManagedAPIKeyID > 0 {
		s.deleteManagedAPIKeyIfUnreferenced(ctx, monitor.ManagedAPIKeyID, monitor.ManagedAPIKeyOwnerID, id)
	}
	if s.scheduler != nil {
		s.scheduler.Unschedule(id)
	}
	return nil
}

func (s *ChannelMonitorService) deleteManagedAPIKeyIfUnreferenced(ctx context.Context, keyID, ownerID, excludeMonitorID int64) {
	if keyID <= 0 || ownerID <= 0 || s.apiKeyService == nil {
		return
	}
	for page := 1; ; page++ {
		items, total, err := s.repo.List(ctx, ChannelMonitorListParams{Page: page, PageSize: 200})
		if err != nil {
			slog.Error("channel_monitor: failed to count managed API key references", "key_id", keyID, "error", err)
			return
		}
		for _, monitor := range items {
			if monitor.ID != excludeMonitorID && monitor.ManagedAPIKeyID == keyID {
				return
			}
		}
		if int64(page*200) >= total || len(items) == 0 {
			break
		}
	}
	if err := s.apiKeyService.Delete(ctx, keyID, ownerID); err != nil {
		slog.Error("channel_monitor: failed to delete unreferenced managed API key", "key_id", keyID, "owner_id", ownerID, "error", err)
	}
}

// ListHistory 列出某个监控最近的检测历史.
// model 为空表示返回所有模型；limit <= 0 时使用默认值，超过上限会被截断。
func (s *ChannelMonitorService) ListHistory(ctx context.Context, id int64, model string, limit int) ([]*ChannelMonitorHistoryEntry, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = MonitorHistoryDefaultLimit
	}
	if limit > MonitorHistoryMaxLimit {
		limit = MonitorHistoryMaxLimit
	}
	entries, err := s.repo.ListHistory(ctx, id, strings.TrimSpace(model), limit)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}
	return entries, nil
}

// ---------- 业务 ----------

// RunCheck 同步触发对一个监控的检测：并发跑 primary + extra 模型，
// 写历史记录并更新 last_checked_at。返回每个模型的检测结果。
func (s *ChannelMonitorService) RunCheck(ctx context.Context, id int64) ([]*CheckResult, error) {
	m, err := s.Get(ctx, id) // 已解密 APIKey
	if err != nil {
		return nil, err
	}
	if monitorCheckModeUsesQuota(defaultCheckMode(m.CheckMode)) {
		return s.runQuotaMonitorCheck(ctx, m)
	}
	if defaultMonitorMode(m.MonitorMode) == MonitorModePassive {
		results, err := s.runPassiveCheck(ctx, m)
		if err != nil {
			return nil, err
		}
		s.persistCheckResults(ctx, m, results)
		return results, nil
	}
	if m.ManagedAPIKeyID > 0 && !sameMonitorOrigin(m.Endpoint, s.managedOrigin) {
		return nil, ErrChannelMonitorManagedAPIKeyOriginMismatch
	}
	if m.APIKeyDecryptFailed {
		return nil, ErrChannelMonitorAPIKeyDecryptFailed
	}
	results := s.runChecksConcurrent(ctx, m)
	s.persistCheckResults(ctx, m, results)
	return results, nil
}

func (s *ChannelMonitorService) runPassiveCheck(ctx context.Context, m *ChannelMonitor) ([]*CheckResult, error) {
	if err := validatePassiveTargetIDs(m.ChannelID, m.GroupID); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	// 右端回退 settlement lag，避免把尚未落库的成功请求当成缺失而拉低成功率。
	end := now.Add(-monitorPassiveSettlementLag)
	start := end.Add(-time.Duration(m.IntervalSeconds) * time.Second)
	s.expandAllPassiveModels(ctx, m)
	models := append([]string{m.PrimaryModel}, m.ExtraModels...)
	samples, err := s.repo.ComputePassiveSamples(ctx, m.ChannelID, m.GroupID, m.Provider, models, start, end)
	if err != nil {
		return nil, err
	}
	minSamples := s.viewerPolicy(ctx).PassiveMinSamples
	results := make([]*CheckResult, 0, len(samples))
	for _, sample := range samples {
		results = append(results, passiveSampleToCheckResultWithMinimum(sample, now, minSamples))
	}
	return results, nil
}

func (s *ChannelMonitorService) expandAllPassiveModels(ctx context.Context, monitor *ChannelMonitor) {
	if monitor == nil || !monitor.AllModels || defaultMonitorMode(monitor.MonitorMode) != MonitorModePassive {
		return
	}
	models, err := s.loadAvailablePassiveModels(ctx, monitor)
	if err != nil {
		slog.Warn("channel_monitor: load all passive models failed; keeping last known list", "monitor_id", monitor.ID, "error", err)
		models = monitor.AllModelsSnapshot
	} else if !equalModelLists(models, monitor.AllModelsSnapshot) {
		if repo, ok := s.repo.(ChannelMonitorModelSnapshotRepository); ok && monitor.ID > 0 {
			if err := repo.UpdateAllModelsSnapshot(ctx, monitor.ID, models); err != nil {
				slog.Warn("channel_monitor: save all-model snapshot failed", "monitor_id", monitor.ID, "error", err)
			}
		}
		monitor.AllModelsSnapshot = append([]string{}, models...)
	}
	monitor.ExtraModels = mergePassiveModels(monitor.PrimaryModel, monitor.ExtraModels, models)
}

func (s *ChannelMonitorService) loadAvailablePassiveModels(ctx context.Context, monitor *ChannelMonitor) ([]string, error) {
	if s.modelSource == nil {
		return nil, fmt.Errorf("available-model source is unavailable")
	}
	groupIDs := make([]int64, 0, 1)
	if monitor.GroupID != nil {
		groupIDs = append(groupIDs, *monitor.GroupID)
	} else if monitor.ChannelID != nil {
		if s.channelRepo == nil {
			return nil, fmt.Errorf("channel repository is unavailable")
		}
		ids, err := s.channelRepo.GetGroupIDs(ctx, *monitor.ChannelID)
		if err != nil {
			return nil, fmt.Errorf("resolve channel groups: %w", err)
		}
		groupIDs = append(groupIDs, ids...)
	} else {
		return nil, ErrChannelMonitorMissingTarget
	}
	models := make([]string, 0)
	for _, id := range groupIDs {
		groupID := id
		available, err := s.modelSource.GetAvailableModelsWithError(ctx, &groupID, monitor.Provider)
		if err != nil {
			return nil, fmt.Errorf("load available models for group %d: %w", id, err)
		}
		models = append(models, available...)
	}
	return normalizePassiveModels(monitor.PrimaryModel, models), nil
}
