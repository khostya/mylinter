package plugin

import (
	"fmt"

	"github.com/khostya/mylinter/internal/analyzer"
	"github.com/khostya/mylinter/internal/config"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

const PluginName = "mylinter"

type pluginSettings struct {
	EnabledRules   []config.Rule `json:"enabled_rules"`
	SecretKeywords []string      `json:"secret_keywords"`
	SecretPatterns []string      `json:"secret_patterns"`
	AllowedSymbols []string      `json:"allowed_symbols"`
}

type modulePlugin struct {
	cfg config.Config
}

func init() { //nolint: gochecknoinits
	register.Plugin(PluginName, New)
}

func New(raw any) (register.LinterPlugin, error) {
	settings, err := register.DecodeSettings[pluginSettings](raw)
	if err != nil {
		return nil, fmt.Errorf("decode settings: %w", err)
	}

	cfg, err := loadPluginConfig(settings)
	if err != nil {
		return nil, fmt.Errorf("load plugin config: %w", err)
	}

	return &modulePlugin{cfg: cfg}, nil
}

func (p *modulePlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.New(analyzer.WithConfig(p.cfg))}, nil
}

func (p *modulePlugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func loadPluginConfig(settings pluginSettings) (config.Config, error) {
	cfg := config.Default()

	if settings.EnabledRules != nil {
		cfg.EnabledRules = settings.EnabledRules
	}
	if settings.SecretKeywords != nil {
		cfg.SecretKeywords = settings.SecretKeywords
	}
	if settings.SecretPatterns != nil {
		cfg.SecretPatterns = settings.SecretPatterns
	}
	if settings.AllowedSymbols != nil {
		cfg.AllowedSymbols = settings.AllowedSymbols
	}

	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return config.Config{}, fmt.Errorf("validate settings: %w", err)
	}

	return cfg, nil
}
