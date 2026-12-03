package service

import (
	"context"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
)

func grokMappingSettings(values map[string]string) xai.ModelMappingOptions {
	return xai.ModelMappingOptions{
		DefaultText:          xai.ResolveDefaultTextModel(values[SettingKeyGrokDefaultTextModel]),
		EnableCrossClientMap: !isFalseSettingValue(values[SettingKeyGrokCrossClientModelMapEnabled]),
	}
}

func publishGrokMappingSettings(opts xai.ModelMappingOptions) {
	if opts != xai.RuntimeModelMappingOptions() {
		xai.SetRuntimeModelMappingOptions(opts)
	}
}

func (s *SettingService) loadGrokMappingSettings(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, codexRestrictionPolicyDBTimeout)
	defer cancel()
	values, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyGrokDefaultTextModel, SettingKeyGrokCrossClientModelMapEnabled})
	if err != nil {
		return err
	}
	publishGrokMappingSettings(grokMappingSettings(values))
	return nil
}
