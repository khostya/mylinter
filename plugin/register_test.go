package plugin

import (
	"testing"

	"github.com/khostya/mylinter/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPlugin(t *testing.T) {
	p, err := New(map[string]any{
		"enabled_rules":   []any{"no-sensitive-data"},
		"secret_keywords": []any{"session"},
		"secret_patterns": []any{`(?i)api[-_ ]?key`},
		"allowed_symbols": []any{"$"},
	})
	require.NoError(t, err)

	assert.NotEmpty(t, p.GetLoadMode())

	analyzers, err := p.BuildAnalyzers()
	require.NoError(t, err)

	assert.Len(t, analyzers, 1)

	module, ok := p.(*modulePlugin)
	require.True(t, ok)
	assert.Equal(t, []config.Rule{config.RuleNoSensitive}, module.cfg.EnabledRules)
	assert.Equal(t, []string{"session"}, module.cfg.SecretKeywords)
	assert.Equal(t, []string{`(?i)api[-_ ]?key`}, module.cfg.SecretPatterns)
	assert.Equal(t, []string{"$"}, module.cfg.AllowedSymbols)
}

func TestNewPlugin_RejectsConfigPath(t *testing.T) {
	_, err := New(map[string]any{
		"config_path": "mylinter.yml",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "config_path")
}

func TestNewPlugin_RejectsUnknownRule(t *testing.T) {
	_, err := New(map[string]any{
		"enabled_rules": []any{"unknown-rule"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown rule")
}

func TestNewPlugin_NormalizesEnabledRules(t *testing.T) {
	p, err := New(map[string]any{
		"enabled_rules": []any{" No-Sensitive-Data ", "english-only", "ENGLISH-ONLY"},
	})
	require.NoError(t, err)

	analyzers, err := p.BuildAnalyzers()
	require.NoError(t, err)
	assert.Len(t, analyzers, 1)

	module, ok := p.(*modulePlugin)
	require.True(t, ok)
	assert.Equal(t, []config.Rule{config.RuleNoSensitive, config.RuleEnglishOnly}, module.cfg.EnabledRules)
}

func TestNewPlugin_RejectsMixedValidAndInvalidRule(t *testing.T) {
	_, err := New(map[string]any{
		"enabled_rules": []any{"no-sensitive-data", "unknown-rule"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown rule")
}
