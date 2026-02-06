package provider

import (
	"fmt"

	"github.com/Tencent/OLD-MONKEY/internal/types"
)

const (
	MoonshotBaseURL = "https://api.moonshot.ai/v1"
)

// MoonshotProvider  Moonshot AI (Kimi)  Provider 
type MoonshotProvider struct{}

func init() {
	Register(&MoonshotProvider{})
}

// Info  Moonshot provider 
func (p *MoonshotProvider) Info() ProviderInfo {
	return ProviderInfo{
		Name:        ProviderMoonshot,
		DisplayName: "Moonshot AI",
		Description: "kimi-k2-turbo-preview, moonshot-v1-8k-vision-preview, etc.",
		DefaultURLs: map[types.ModelType]string{
			types.ModelTypeKnowledgeQA: MoonshotBaseURL,
			types.ModelTypeVLLM:        MoonshotBaseURL,
		},
		ModelTypes: []types.ModelType{
			types.ModelTypeKnowledgeQA,
			types.ModelTypeVLLM,
		},
		RequiresAuth: true,
	}
}

// ValidateConfig  Moonshot provider 
func (p *MoonshotProvider) ValidateConfig(config *Config) error {
	if config.BaseURL == "" {
		return fmt.Errorf("base URL is required for Moonshot provider")
	}
	if config.APIKey == "" {
		return fmt.Errorf("API key is required for Moonshot provider")
	}
	if config.ModelName == "" {
		return fmt.Errorf("model name is required")
	}
	return nil
}
