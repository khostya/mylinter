package analyzer

import (
	"testing"

	"github.com/khostya/mylinter/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveConfig_RejectsUnknownRuleInFixedConfig(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		EnabledRules: []config.Rule{" Unknown-Rule "},
	}

	_, err := resolveConfig(options{fixedCfg: &cfg})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown rule")
}

func TestResolveConfig_NormalizesValidFixedConfig(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		EnabledRules: []config.Rule{" No-Sensitive-Data ", "english-only", "ENGLISH-ONLY"},
	}

	resolved, err := resolveConfig(options{fixedCfg: &cfg})
	require.NoError(t, err)
	assert.Equal(t, []config.Rule{config.RuleNoSensitive, config.RuleEnglishOnly}, resolved.EnabledRules)
}
