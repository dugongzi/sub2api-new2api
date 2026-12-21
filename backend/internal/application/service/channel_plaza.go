package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

const plazaCacheTTL = 45 * time.Second

type plazaCacheKey struct {
	cnyEnabled       bool
	autoPublicModels bool
	withModelSource  bool
}

func (k plazaCacheKey) sfKey() string {
	return fmt.Sprintf("plaza:%t:%t:%t", k.autoPublicModels, k.withModelSource, k.cnyEnabled)
}

type plazaSnapshot struct {
	groups   []PlazaGroup
	loadedAt time.Time
}

// PlazaModelCapabilities describes display-only model metadata exposed in the
// compact plaza catalog so the UI can show context/cache/reasoning/vision tags.
type PlazaModelCapabilities struct {
	Mode                  string
	SupportsPromptCaching bool
	LongContextThreshold  int
	SupportsVision        bool
	SupportsReasoning     bool
}

// PlazaOfficialPricing 模型广场展示用的 LiteLLM 官方参考价（USD per token）。
// 字段为 nil 表示官方数据中该项缺失（0 视为未配置）。
type PlazaOfficialPricing struct {
	Currency           string
	InputPrice         *float64
	OutputPrice        *float64
	CacheWritePrice    *float64 // 5m 缓存写入（= LiteLLM cache_creation）
	CacheWrite1hPrice  *float64 // 1h 缓存写入（LiteLLM cache_creation_above_1hr）
	CacheWrite12hPrice *float64 // OpenAI 12h 缓存写入（按计费默认策略推导）
	CacheReadPrice     *float64
	// Intervals 官方长上下文阶梯（多档时给出），不受分组开关影响。
	Intervals []PricingInterval
}

// PlazaModel 模型广场中单个模型条目：按实收口径合成的展示定价 + 官方参考价。
type PlazaModel struct {
	Name            string
	Platform        string
	Pricing         *ChannelModelPricing
	OfficialPricing *PlazaOfficialPricing
	// LongContextBasis 多档时的计价基准（整单 / 仅超出部分），单档为空。
	LongContextBasis ContextPricingBasis
	// TimePricing 计费会生效的分时倍率时段；无分时为 nil。
	TimePricing  *TimePricingSchedule
	Capabilities *PlazaModelCapabilities
	Currency     string // "CNY" when Pricing is the official RMB price; empty = USD
}

// PlazaGroup 模型广场中以分组为顶层的条目。
//
// 与 AvailableGroupRef 相比多了 Description 与 Models；Models 来自该分组关联渠道的
// 支持模型（按分组平台隔离，防跨平台泄漏），与「可用渠道」页口径一致。
type PlazaGroup struct {
	ID                   int64
	Name                 string
	Description          string
	I18n                 GroupI18n
	Platform             string
	SubscriptionType     string
	RateMultiplier       float64
	SortOrder            int
	PeakRateEnabled      bool
	PeakStart            string
	PeakEnd              string
	PeakRateMultiplier   float64
	IsExclusive          bool
	ImageRateIndependent bool
	ImageRateMultiplier  float64
	VideoRateIndependent bool
	VideoRateMultiplier  float64
	// LongContextPricingEnabled 分组是否按上下文长度应用阶梯价；关闭时模型展示的是最低档。
	LongContextPricingEnabled bool
	Models                    []PlazaModel
}

// PlazaModelSource supplies the schedulable-account model names used by the
// optional automatic public-group catalog. GatewayService implements this
// interface without making ChannelService depend on gateway orchestration.
type PlazaModelSource interface {
	GetAvailableModels(ctx context.Context, groupID *int64, platform string) []string
}

// PlazaListOptions controls display-only model discovery for the plaza.
type PlazaListOptions struct {
	AutoPublicModels bool
	ModelSource      PlazaModelSource
}

// InvalidatePlazaCache clears cached plaza snapshots so subsequent reads rebuild
// from the latest channels, groups, and pricing configuration.
func (s *ChannelService) InvalidatePlazaCache() {
	if s == nil {
		return
	}
	s.plazaCacheMu.Lock()
	s.plazaCacheGeneration++
	s.plazaSnapshots = nil
	s.plazaCacheMu.Unlock()
	for _, autoPublic := range []bool{false, true} {
		for _, withSource := range []bool{false, true} {
			for _, cnyEnabled := range []bool{false, true} {
				s.plazaCacheSF.Forget((plazaCacheKey{
					cnyEnabled:       cnyEnabled,
					autoPublicModels: autoPublic,
					withModelSource:  withSource,
				}).sfKey())
			}
		}
	}
}

// ListPlazaGroups 返回模型广场数据：每个活跃分组附带其可用模型与定价。
//
// 使用 45s 进程内快照缓存 + singleflight 防击穿；写路径调用 InvalidateCache/InvalidatePlazaCache
// 时立即失效，避免多分组 × 多模型场景下重复查库与全量聚合。
func (s *ChannelService) ListPlazaGroups(ctx context.Context, opts PlazaListOptions) ([]PlazaGroup, error) {
	key := plazaCacheKey{
		cnyEnabled:       s.billingService != nil && s.billingService.cnyPricingEnabled != nil && s.billingService.cnyPricingEnabled(),
		autoPublicModels: opts.AutoPublicModels,
		withModelSource:  opts.ModelSource != nil,
	}
	if snap := s.loadPlazaSnapshot(key); snap != nil {
		return snap.groups, nil
	}

	result, err, _ := s.plazaCacheSF.Do(key.sfKey(), func() (any, error) {
		if snap := s.loadPlazaSnapshot(key); snap != nil {
			return snap.groups, nil
		}
		s.plazaCacheMu.Lock()
		gen := s.plazaCacheGeneration
		s.plazaCacheMu.Unlock()

		buildCtx := ctx
		if buildCtx == nil {
			buildCtx = context.Background()
		}
		groups, err := s.buildPlazaGroups(context.WithoutCancel(buildCtx), opts)
		if err != nil {
			return nil, err
		}

		s.plazaCacheMu.Lock()
		if gen == s.plazaCacheGeneration {
			if s.plazaSnapshots == nil {
				s.plazaSnapshots = make(map[plazaCacheKey]*plazaSnapshot, 4)
			}
			s.plazaSnapshots[key] = &plazaSnapshot{
				groups:   groups,
				loadedAt: time.Now(),
			}
		}
		s.plazaCacheMu.Unlock()
		return groups, nil
	})
	if err != nil {
		return nil, err
	}
	groups, _ := result.([]PlazaGroup)
	return groups, nil
}

func (s *ChannelService) loadPlazaSnapshot(key plazaCacheKey) *plazaSnapshot {
	s.plazaCacheMu.Lock()
	defer s.plazaCacheMu.Unlock()
	if s.plazaSnapshots == nil {
		return nil
	}
	snap := s.plazaSnapshots[key]
	if snap == nil || time.Since(snap.loadedAt) >= plazaCacheTTL {
		return nil
	}
	return snap
}

func (s *ChannelService) buildPlazaGroups(ctx context.Context, opts PlazaListOptions) ([]PlazaGroup, error) {
	channels, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active groups: %w", err)
	}

	sort.SliceStable(channels, func(i, j int) bool {
		return strings.ToLower(channels[i].Name) < strings.ToLower(channels[j].Name)
	})

	byGroup := make(map[int64]*PlazaGroup, len(groups))
	groupByID := make(map[int64]*Group, len(groups))
	order := make([]int64, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		// ListActive returns repository values, unlike compiled auth prototypes.
		// Build once per group, then share the index across its displayed models.
		if g.modelPricingIndex == nil {
			g.compileModelPricingIndex()
		}
		byGroup[g.ID] = &PlazaGroup{
			ID:                        g.ID,
			Name:                      g.Name,
			Description:               g.Description,
			I18n:                      g.I18n,
			Platform:                  g.Platform,
			SubscriptionType:          g.SubscriptionType,
			RateMultiplier:            g.RateMultiplier,
			PeakRateEnabled:           g.PeakRateEnabled,
			PeakStart:                 g.PeakStart,
			PeakEnd:                   g.PeakEnd,
			PeakRateMultiplier:        g.PeakRateMultiplier,
			IsExclusive:               g.IsExclusive,
			ImageRateIndependent:      g.ImageRateIndependent,
			ImageRateMultiplier:       g.ImageRateMultiplier,
			VideoRateIndependent:      g.VideoRateIndependent,
			VideoRateMultiplier:       g.VideoRateMultiplier,
			LongContextPricingEnabled: g.LongContextPricingEnabled,
			SortOrder:                 g.SortOrder,
		}
		groupByID[g.ID] = g
		order = append(order, g.ID)
	}

	// modelIdx[groupID][platform/modelName] = index into byGroup[groupID].Models
	modelIdx := make(map[int64]map[string]int, len(groups))
	addModel := func(pg *PlazaGroup, model PlazaModel) {
		model.Name = strings.TrimSpace(model.Name)
		model.Platform = strings.TrimSpace(model.Platform)
		if model.Name == "" || model.Platform == "" {
			return
		}
		idx := modelIdx[pg.ID]
		if idx == nil {
			idx = make(map[string]int)
			modelIdx[pg.ID] = idx
		}
		key := strings.ToLower(model.Platform) + "\x00" + strings.ToLower(model.Name)
		if at, seen := idx[key]; seen {
			// 先见者胜；仅当已存条目无定价而新条目有定价时升级。
			if pg.Models[at].Pricing == nil && model.Pricing != nil {
				pg.Models[at].Pricing = model.Pricing
				pg.Models[at].Currency = model.Currency
			}
			return
		}
		idx[key] = len(pg.Models)
		pg.Models = append(pg.Models, model)
	}

	accountCache := newPlazaGroupAccountCache(opts.ModelSource)
	availableCache := newPlazaAvailableModelsCache(opts.ModelSource)
	channelByGroupID := make(map[int64]*Channel, len(groups))

	for i := range channels {
		ch := &channels[i]
		if ch.Status != StatusActive {
			continue
		}
		ch.normalizeBillingModelSource()
		supported := ch.SupportedModels()
		s.fillGlobalPricingFallback(supported)

		for _, gid := range ch.GroupIDs {
			pg, ok := byGroup[gid]
			if !ok {
				continue
			}
			if _, exists := channelByGroupID[gid]; !exists {
				channelByGroupID[gid] = ch
			}
			group := groupByID[gid]
			var groupAccounts []Account
			if accountCache != nil {
				groupAccounts, err = accountCache.accountsForGroup(ctx, gid)
				if err != nil {
					return nil, fmt.Errorf("list group %d model catalog accounts: %w", gid, err)
				}
			}
			for j := range supported {
				m := supported[j]
				if !isPlatformPricingMatch(pg.Platform, m.Platform) {
					continue
				}
				if !groupAllowsPlazaModel(group, m.Name) {
					continue
				}
				routedModel := channelMappedTargetModel(ch, m.Platform, m.Name)
				if accountCache != nil {
					if !accountsSupportPlazaModel(groupAccounts, m.Platform, m.Name, routedModel) {
						continue
					}
				} else if availableCache != nil {
					if available := availableCache.get(ctx, gid, m.Platform); available != nil &&
						!modelInAvailableList(available, m.Name, routedModel) {
						continue
					}
				}
				addModel(pg, PlazaModel{
					Name:     m.Name,
					Platform: m.Platform,
					Pricing:  m.Pricing,
					Currency: m.Currency,
				})
			}
		}
	}

	if opts.AutoPublicModels {
		for _, gid := range order {
			pg := byGroup[gid]
			if pg.IsExclusive {
				continue
			}
			group := groupByID[gid]
			groupChannel := channelByGroupID[gid]
			for _, platform := range plazaAutoPlatforms(pg.Platform) {
				candidates, err := resolvePlazaAutoCandidates(ctx, group, groupChannel, platform, accountCache, availableCache)
				if err != nil {
					return nil, fmt.Errorf("resolve plaza auto models for group %d: %w", gid, err)
				}
				for _, modelName := range candidates {
					addModel(pg, PlazaModel{
						Name:     modelName,
						Platform: platform,
						Pricing:  s.plazaFallbackPricing(modelName),
						Currency: s.plazaCurrency(modelName),
					})
				}
			}
		}
	}

	officialMemo := make(map[string]*PlazaOfficialPricing)
	capMemo := make(map[string]*PlazaModelCapabilities)
	out := make([]PlazaGroup, 0, len(order))
	for _, gid := range order {
		pg := byGroup[gid]
		if len(pg.Models) == 0 {
			continue
		}
		sort.SliceStable(pg.Models, func(i, j int) bool {
			if pg.Models[i].Name != pg.Models[j].Name {
				return pg.Models[i].Name < pg.Models[j].Name
			}
			return pg.Models[i].Platform < pg.Models[j].Platform
		})
		for j := range pg.Models {
			s.fillDisplayPricing(ctx, &pg.Models[j], groupByID[gid])
			pg.Models[j].OfficialPricing = s.lookupOfficialPricing(ctx, pg.Models[j].Name, officialMemo)
			pg.Models[j].Capabilities = s.lookupModelCapabilities(pg.Models[j].Name, pg.Models[j].Pricing, capMemo)
		}
		out = append(out, *pg)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].RateMultiplier != out[j].RateMultiplier {
			return out[i].RateMultiplier < out[j].RateMultiplier
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// fillDisplayPricing 把模型的展示定价换成实收口径：
// token 模型取计费阶梯表（单价与档位均由真实计费函数得出），
// 图片/按次模型（或阶梯表不可用时）沿用渠道定价与分组图片档位价。
func (s *ChannelService) fillDisplayPricing(ctx context.Context, m *PlazaModel, g *Group) {
	if groupPricing := g.modelPricingFor(m.Name); groupPricing != nil {
		m.Pricing = groupPricing
		m.Currency = ""
		// 分组模型级固定价就是实收价，不能再被分组图片兜底档位覆盖。
		// 否则模型广场会显示 image_price_1k/2k/4k，而实际按 model_pricing 扣费。
		if groupPricing.BillingMode == BillingModeImage || groupPricing.BillingMode == BillingModePerRequest {
			return
		}
	}
	if s.billingService != nil {
		resolver := NewModelPricingResolver(s, s.billingService)
		sched, err := s.plazaTokenSchedule(ctx, resolver, m.Name, g, m.Platform)
		if err == nil && sched != nil && len(sched.Tiers) > 0 {
			m.Pricing = plazaPricingFromSchedule(m.Pricing, sched)
			if len(sched.Tiers) > 1 {
				m.LongContextBasis = sched.Basis
			}
			m.TimePricing = sched.TimePricing
			return
		}
	}
	m.Pricing = plazaImageDisplayPricing(m.Pricing, g)
}

// plazaPricingFromSchedule 把阶梯表压成展示用的 ChannelModelPricing：
// 平价取首档单价，多档时 Intervals 逐档给出绝对单价；图片/按次字段沿用原始定价。
func plazaPricingFromSchedule(raw *ChannelModelPricing, sched *ContextPricingSchedule) *ChannelModelPricing {
	out := &ChannelModelPricing{BillingMode: BillingModeToken}
	if raw != nil {
		out.ImageInputPrice = raw.ImageInputPrice
		out.ImageOutputPrice = raw.ImageOutputPrice
		out.PerRequestPrice = raw.PerRequestPrice
		out.ReasoningEffortMultipliers = reasoningEffortMultipliersFromPricing(raw)
	}
	first := sched.Tiers[0]
	out.InputPrice = first.Input
	out.OutputPrice = first.Output
	out.CacheWritePrice = first.CacheWrite
	out.CacheWrite1hPrice = first.CacheWrite1h
	out.CacheWrite12hPrice = first.CacheWrite12h
	out.CacheReadPrice = first.CacheRead
	if len(sched.Tiers) > 1 {
		out.Intervals = plazaIntervalsFromTiers(sched.Tiers)
	}
	return out
}

// plazaImageDisplayPricing returns a display-only clone for image pricing. Each
// standard size uses the group override first, then the matching channel tier,
// then the channel default per-request price. Non-image pricing and groups
// without image overrides retain the original pointer.
func plazaImageDisplayPricing(p *ChannelModelPricing, g *Group) *ChannelModelPricing {
	if p == nil || g == nil || p.BillingMode != BillingModeImage {
		return p
	}
	if g.ImagePrice1K == nil && g.ImagePrice2K == nil && g.ImagePrice4K == nil {
		return p
	}

	channelTierPrice := func(label string) *float64 {
		for i := range p.Intervals {
			interval := &p.Intervals[i]
			if strings.EqualFold(strings.TrimSpace(interval.TierLabel), label) && interval.PerRequestPrice != nil {
				return interval.PerRequestPrice
			}
		}
		return p.PerRequestPrice
	}
	tiers := []struct {
		label      string
		groupPrice *float64
	}{
		{label: "1K", groupPrice: g.ImagePrice1K},
		{label: "2K", groupPrice: g.ImagePrice2K},
		{label: "4K", groupPrice: g.ImagePrice4K},
	}

	clone := *p
	clone.Intervals = make([]PricingInterval, 0, len(tiers))
	for i, tier := range tiers {
		price := tier.groupPrice
		if price == nil {
			price = channelTierPrice(tier.label)
		}
		if price == nil {
			continue
		}
		value := *price
		clone.Intervals = append(clone.Intervals, PricingInterval{
			TierLabel:       tier.label,
			PerRequestPrice: &value,
			SortOrder:       i,
		})
	}
	return &clone
}

func plazaAutoPlatforms(groupPlatform string) []string {
	switch groupPlatform {
	case PlatformComposite:
		return matchingPlatforms(groupPlatform)
	case PlatformAnthropic, PlatformGemini, PlatformOpenAI, PlatformAntigravity, PlatformGrok,
		PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax, PlatformOpenCodeGo, PlatformCommandCode, PlatformCline, PlatformMultimodal:
		return []string{groupPlatform}
	default:
		return nil
	}
}

func plazaDefaultModelCandidateIDs(platform string) []string {
	switch platform {
	case PlatformAnthropic, PlatformGemini, PlatformOpenAI, PlatformAntigravity, PlatformGrok,
		PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax, PlatformOpenCodeGo, PlatformCommandCode, PlatformCline, PlatformMultimodal:
		return defaultModelsListCandidateIDs(platform)
	default:
		return nil
	}
}

func mergePlazaModelIDs(primary, secondary []string) []string {
	seen := make(map[string]struct{}, len(primary)+len(secondary))
	merged := make([]string, 0, len(primary)+len(secondary))
	for _, models := range [][]string{primary, secondary} {
		for _, model := range models {
			model = strings.TrimSpace(model)
			if model == "" {
				continue
			}
			key := strings.ToLower(model)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			merged = append(merged, model)
		}
	}
	return merged
}

// plazaFallbackPricing converts the global catalog price into the same
// display-only channel shape used by existing plaza rows. It never changes the
// channel cache or the billing path.
func (s *ChannelService) plazaFallbackPricing(modelName string) *ChannelModelPricing {
	if s.pricingService == nil {
		return nil
	}
	return synthesizePricingFromLiteLLM(s.pricingService.GetModelPricing(modelName), nil)
}

// lookupOfficialPricing 查询模型的官方参考价（与计费同源：LiteLLM → 内置兜底 → 模型策略），
// 带 memo 避免同名模型重复解析。官方阶梯按无分组、无渠道的口径查阶梯表。
// billingService 为 nil（测试场景）或查不到时返回 nil。
func (s *ChannelService) lookupOfficialPricing(ctx context.Context, modelName string, memo map[string]*PlazaOfficialPricing) *PlazaOfficialPricing {
	if s.billingService == nil {
		return nil
	}
	if cached, ok := memo[modelName]; ok {
		return cached
	}
	var result *PlazaOfficialPricing
	if mp, err := s.billingService.GetModelPricing(modelName); err == nil && mp != nil {
		result = &PlazaOfficialPricing{
			Currency:        s.plazaCurrency(modelName),
			InputPrice:      nonZeroPtr(mp.InputPricePerToken),
			OutputPrice:     nonZeroPtr(mp.OutputPricePerToken),
			CacheWritePrice: nonZeroPtr(mp.CacheCreationPricePerToken),
			CacheReadPrice:  nonZeroPtr(mp.CacheReadPricePerToken),
		}
		// 计费只在支持 5m/1h 分档时使用 1h 价，其余情况 1h 价对用户无意义。
		if mp.SupportsCacheBreakdown {
			result.CacheWrite1hPrice = nonZeroPtr(mp.CacheCreation1hPrice)
		}
		result.CacheWrite12hPrice = mp.CacheCreation12hPricePerToken
		resolver := NewModelPricingResolver(s, s.billingService)
		sched, schedErr := s.plazaTokenSchedule(ctx, resolver, modelName, nil, "")
		if schedErr == nil && sched != nil && len(sched.Tiers) > 1 {
			result.Intervals = plazaIntervalsFromTiers(sched.Tiers)
		}
		if result.InputPrice == nil && result.OutputPrice == nil &&
			result.CacheWritePrice == nil && result.CacheWrite1hPrice == nil &&
			result.CacheWrite12hPrice == nil && result.CacheReadPrice == nil && len(result.Intervals) == 0 {
			result = nil
		}
	}
	memo[modelName] = result
	return result
}

// plazaIntervalsFromTiers 把官方阶梯表压成展示用的区间列表（绝对单价，按上下文升序）。
func plazaIntervalsFromTiers(tiers []ContextPricingTier) []PricingInterval {
	intervals := make([]PricingInterval, 0, len(tiers))
	for i, t := range tiers {
		intervals = append(intervals, PricingInterval{
			MinTokens:          t.MinTokens,
			MaxTokens:          t.MaxTokens,
			TierLabel:          t.Label,
			InputPrice:         t.Input,
			OutputPrice:        t.Output,
			CacheWritePrice:    t.CacheWrite,
			CacheWrite1hPrice:  t.CacheWrite1h,
			CacheWrite12hPrice: t.CacheWrite12h,
			CacheReadPrice:     t.CacheRead,
			SortOrder:          i,
		})
	}
	return intervals
}

func (s *ChannelService) lookupModelCapabilities(
	modelName string,
	pricing *ChannelModelPricing,
	memo map[string]*PlazaModelCapabilities,
) *PlazaModelCapabilities {
	key := strings.ToLower(strings.TrimSpace(modelName))
	if key == "" {
		return nil
	}
	if cached, ok := memo[key]; ok {
		return cached
	}

	caps := &PlazaModelCapabilities{}
	if pricing != nil {
		if pricing.BillingMode != "" && pricing.BillingMode != BillingModeToken {
			caps.Mode = string(pricing.BillingMode)
		}
		if pricing.CacheWritePrice != nil || pricing.CacheWrite1hPrice != nil ||
			pricing.CacheWrite12hPrice != nil || pricing.CacheReadPrice != nil {
			caps.SupportsPromptCaching = true
		}
		for _, iv := range pricing.Intervals {
			if iv.MaxTokens != nil && *iv.MaxTokens > caps.LongContextThreshold {
				caps.LongContextThreshold = *iv.MaxTokens
			}
			if iv.MinTokens > caps.LongContextThreshold {
				caps.LongContextThreshold = iv.MinTokens
			}
		}
	}
	if s.pricingService != nil {
		if lp := s.pricingService.GetModelPricing(modelName); lp != nil {
			if caps.Mode == "" && lp.Mode != "" {
				caps.Mode = lp.Mode
			}
			if lp.SupportsPromptCaching || lp.CacheReadInputTokenCost > 0 || lp.CacheCreationInputTokenCost > 0 {
				caps.SupportsPromptCaching = true
			}
			if lp.LongContextInputTokenThreshold > caps.LongContextThreshold {
				caps.LongContextThreshold = lp.LongContextInputTokenThreshold
			}
			if lp.InputCostPerImageToken > 0 {
				caps.SupportsVision = true
			}
		}
	}
	if inferModelSupportsVision(key) {
		caps.SupportsVision = true
	}
	if inferModelSupportsReasoning(key) {
		caps.SupportsReasoning = true
	}
	if caps.Mode == "" && !caps.SupportsPromptCaching && caps.LongContextThreshold == 0 &&
		!caps.SupportsVision && !caps.SupportsReasoning {
		memo[key] = nil
		return nil
	}
	memo[key] = caps
	return caps
}

func inferModelSupportsVision(lower string) bool {
	if strings.Contains(lower, "image") || strings.Contains(lower, "video") || strings.Contains(lower, "veo") || strings.Contains(lower, "sora") {
		return false
	}
	for _, token := range []string{
		"claude-3", "claude-4", "claude-opus-4", "claude-sonnet-4", "claude-haiku-4",
		"gpt-4o", "gpt-4.1", "gpt-5", "o3", "o4",
		"gemini-", "grok-2-vision", "grok-3", "grok-4", "vl", "kimi-k2.5",
	} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func inferModelSupportsReasoning(lower string) bool {
	for _, token := range []string{
		"o1", "o3", "o4", "gpt-5", "deepseek-r1", "deepseek-reasoner",
		"claude-opus-4", "claude-sonnet-4", "claude-3-7", "claude-3.7",
		"gemini-2.5", "gemini-3", "thinking", "reason", "qwq", "grok-3-mini", "grok-4",
	} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

const PlazaCurrencyCNY = "CNY"

func (s *ChannelService) plazaCurrency(model string) string {
	if s.billingService.CNYOfficialPricing(model) != nil {
		return PlazaCurrencyCNY
	}
	return ""
}
func cnyChannelDisplayPricing(p *ModelPricing) *ChannelModelPricing {
	cacheWrite := p.CacheCreation5mPrice
	if cacheWrite <= 0 {
		cacheWrite = p.CacheCreationPricePerToken
	}
	return &ChannelModelPricing{
		BillingMode:       BillingModeToken,
		InputPrice:        nonZeroPtr(p.InputPricePerToken),
		OutputPrice:       nonZeroPtr(p.OutputPricePerToken),
		CacheWritePrice:   nonZeroPtr(cacheWrite),
		CacheWrite1hPrice: nonZeroPtr(p.CacheCreation1hPrice),
		CacheReadPrice:    nonZeroPtr(p.CacheReadPricePerToken),
	}
}
