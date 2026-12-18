package service

import (
	"context"
	"fmt"
	"strings"
)

func (s *MediaStudioService) resolveGroupModels(ctx context.Context, group Group) []string {
	discovered := s.discoverGroupModels(ctx, group)
	defaults := defaultModelsListCandidateIDs(group.Platform)

	if group.ModelAllowlistEnabled() {
		source := discovered
		if len(source) > 0 {
			if group.Platform == PlatformAnthropic {
				source = mergeMediaStudioModelIDs(source, defaults)
			}
		} else {
			exactAllowlist := make([]string, 0, len(group.ModelAllowlist.Models))
			for _, raw := range group.ModelAllowlist.Models {
				model := strings.TrimSpace(raw)
				if model != "" && !strings.Contains(model, "*") {
					exactAllowlist = append(exactAllowlist, model)
				}
			}
			source = mergeMediaStudioModelIDs(defaults, exactAllowlist)
		}
		return filterConcreteMediaStudioModels(group.ModelAllowlist.FilterForListing(source))
	}

	if group.CustomModelsListEnabled() {
		if len(discovered) > 0 {
			source := discovered
			if group.Platform == PlatformAnthropic {
				source = mergeMediaStudioModelIDs(source, defaults)
			}
			return filterConcreteMediaStudioModels(filterMediaStudioCustomModelsList(source, group.ModelsListConfig.Models))
		}
		return filterConcreteMediaStudioModels(group.ModelsListConfig.Models)
	}

	if len(discovered) > 0 {
		return filterConcreteMediaStudioModels(discovered)
	}
	if group.Platform == PlatformOpenAI && discovered != nil {
		return nil
	}
	return filterConcreteMediaStudioModels(defaults)
}

func (s *MediaStudioService) discoverGroupModels(ctx context.Context, group Group) []string {
	if s.modelCatalog == nil {
		return nil
	}
	gid := group.ID
	if group.Platform == PlatformComposite {
		schedulable := s.modelCatalog.GetSchedulablePlatforms(ctx, &gid)
		var models []string
		for _, platform := range []string{
			PlatformAnthropic, PlatformGemini, PlatformOpenAI, PlatformAntigravity, PlatformGrok,
			PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax,
			PlatformOpenCodeGo, PlatformCommandCode, PlatformCline, PlatformTypeSafe, PlatformMultimodal,
		} {
			pModels := s.modelCatalog.GetAvailableModels(ctx, &gid, platform)
			if len(pModels) == 0 && (platform != PlatformOpenAI || pModels == nil) {
				if _, ok := schedulable[platform]; ok {
					pModels = defaultModelsListCandidateIDs(platform)
				}
			}
			models = append(models, pModels...)
		}
		if routeModels, err := s.modelCatalog.GetCompositeRouteModels(ctx, &gid, "", true); err == nil {
			models = append(models, routeModels...)
		}
		return normalizeMediaStudioModels(models)
	}
	return s.modelCatalog.GetAvailableModels(ctx, &gid, group.Platform)
}

func (s *MediaStudioService) classifyGroupModels(
	ctx context.Context,
	group Group,
	models []string,
) (map[string][]string, error) {
	byModality := map[string][]string{
		"image": nil,
		"video": nil,
		"audio": nil,
		"chat":  nil,
	}
	for _, model := range models {
		var customImage, customVideo, customAudio bool
		if s.customModelCapabilities != nil {
			var err error
			if customImage, err = s.customModelCapabilities.HasCapability(ctx, model, "image"); err != nil {
				return nil, fmt.Errorf("resolve media model image capability: %w", err)
			}
			if customVideo, err = s.customModelCapabilities.HasCapability(ctx, model, "video"); err != nil {
				return nil, fmt.Errorf("resolve media model video capability: %w", err)
			}
			if customAudio, err = s.customModelCapabilities.HasCapability(ctx, model, "audio"); err != nil {
				return nil, fmt.Errorf("resolve media model audio capability: %w", err)
			}
		}

		if customImage || customVideo || customAudio {
			if customImage && mediaStudioPlatformSupportsImage(group.Platform) {
				byModality["image"] = append(byModality["image"], model)
			}
			if customVideo {
				supported := mediaStudioPlatformSupportsVideo(group.Platform)
				if !supported && s.customModelCapabilities != nil {
					if _, configured, err := s.customModelCapabilities.ResolveVideoAPIType(ctx, model); err == nil && configured {
						supported = true
					}
				}
				if supported {
					byModality["video"] = append(byModality["video"], model)
				}
			}
			if customAudio {
				byModality["audio"] = append(byModality["audio"], model)
			}
			continue
		}

		if isBuiltInMediaStudioVideoModel(model) {
			if mediaStudioPlatformSupportsVideo(group.Platform) {
				byModality["video"] = append(byModality["video"], model)
			}
			continue
		}
		if isBuiltInMediaStudioImageModel(model) {
			if mediaStudioPlatformSupportsImage(group.Platform) {
				byModality["image"] = append(byModality["image"], model)
			}
			continue
		}
		if mediaStudioPlatformSupportsChat(group.Platform) {
			byModality["chat"] = append(byModality["chat"], model)
		}
	}
	return byModality, nil
}

func mediaStudioPlatformSupportsImage(platform string) bool {
	switch platform {
	case PlatformOpenAI, PlatformGrok, PlatformMultimodal, PlatformComposite:
		return true
	default:
		return false
	}
}

func mediaStudioPlatformSupportsVideo(platform string) bool {
	switch platform {
	case PlatformGrok, PlatformMultimodal, PlatformComposite:
		return true
	default:
		return false
	}
}

func mediaStudioPlatformSupportsChat(platform string) bool {
	return !IsMultimodal(platform) && platform != PlatformTypeSafe
}

func isBuiltInMediaStudioVideoModel(model string) bool {
	normalized := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(normalized, "grok-imagine-video") ||
		strings.HasPrefix(normalized, "seedance") ||
		strings.HasPrefix(normalized, "dreamina-seedance") ||
		strings.Contains(normalized, "seedance")
}

func isBuiltInMediaStudioImageModel(model string) bool {
	if isOpenAIImageGenerationModel(model) {
		return true
	}
	normalized := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(normalized, "seedream") || strings.Contains(normalized, "seedream")
}

func mergeMediaStudioModelIDs(primary, secondary []string) []string {
	merged := make([]string, 0, len(primary)+len(secondary))
	merged = append(merged, primary...)
	merged = append(merged, secondary...)
	return normalizeMediaStudioModels(merged)
}

func filterConcreteMediaStudioModels(models []string) []string {
	filtered := make([]string, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" || strings.Contains(model, "*") {
			continue
		}
		key := strings.ToLower(model)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		filtered = append(filtered, model)
	}
	return filtered
}

func filterMediaStudioCustomModelsList(availableModels, selectedModels []string) []string {
	if len(selectedModels) == 0 {
		return availableModels
	}
	allowed := make([]string, 0, len(availableModels))
	for _, model := range availableModels {
		model = strings.TrimSpace(model)
		if model != "" {
			allowed = append(allowed, model)
		}
	}
	filtered := make([]string, 0, len(selectedModels))
	for _, model := range selectedModels {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		for _, pattern := range allowed {
			if strings.EqualFold(pattern, model) ||
				(strings.HasSuffix(pattern, "*") && strings.HasPrefix(strings.ToLower(model), strings.ToLower(strings.TrimSuffix(pattern, "*")))) {
				filtered = append(filtered, model)
				break
			}
		}
	}
	return normalizeMediaStudioModels(filtered)
}
