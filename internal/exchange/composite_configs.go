package exchange

// CompositeConfigs combines multiple exchange configuration providers
// into a single unified provider. It implements the ExchangeConfigs interface.
type CompositeConfigs struct {
	providers []ExchangeConfigs
}

// NewCompositeConfigs creates a new composite provider that aggregates
// configurations from multiple individual providers.
func NewCompositeConfigs(providers ...ExchangeConfigs) *CompositeConfigs {
	return &CompositeConfigs{
		providers: providers,
	}
}

// Configs returns all configurations from all registered providers.
func (cc *CompositeConfigs) Configs() []ExchangeConfig {
	var allConfigs []ExchangeConfig
	for _, provider := range cc.providers {
		configs := provider.Configs()
		allConfigs = append(allConfigs, configs...)
	}
	return allConfigs
}

// ConfigByName searches for a configuration by name across all providers.
func (cc *CompositeConfigs) ConfigByName(name string) (ExchangeConfig, bool) {
	for _, provider := range cc.providers {
		if config, found := provider.ConfigByName(name); found {
			return config, true
		}
	}
	return ExchangeConfig{}, false
}

// AddProvider registers a new configuration provider to the composite.
func (cc *CompositeConfigs) AddProvider(provider ExchangeConfigs) {
	cc.providers = append(cc.providers, provider)
}

// Providers returns all currently registered configuration providers.
func (cc *CompositeConfigs) Providers() []ExchangeConfigs {
	return cc.providers
}