package service

// Regular token rates shared by Argon and Carbon, including Priority.
func (s *BillingService) initGeminiArgonFallbackPricing() {
	for _, model := range []string{"gemini-4-argon", "gemini-4-carbon", "gemini-4-argon-cyber-permissive"} {
		s.fallbackPrices[model] = &ModelPricing{
			InputPricePerToken: 4e-6, OutputPricePerToken: 20e-6, CacheReadPricePerToken: 0.2e-6,
			InputPricePerTokenPriority: 7.2e-6, OutputPricePerTokenPriority: 36e-6, CacheReadPricePerTokenPriority: 0.36e-6,
		}
	}
}
