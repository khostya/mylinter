package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	cfg := Default()
	assert.True(t, cfg.Enabled(RuleLowercaseStart))
	assert.True(t, cfg.Enabled(RuleNoSensitive))
	assert.NotEmpty(t, cfg.SecretKeywords)
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		content      string
		wantErr      string
		wantEnabled  []Rule
		wantKeywords []string
		wantPatterns []string
		wantAllowed  []rune
	}{
		{
			name: "valid config",
			content: `enabled_rules:
  - no-sensitive-data
secret_keywords:
  - session
secret_patterns:
  - '(?i)bearer\\s+[A-Za-z0-9-_]+'
allowed_symbols:
  - '$'
`,
			wantEnabled:  []Rule{RuleNoSensitive},
			wantKeywords: []string{"session"},
			wantPatterns: []string{`(?i)bearer\\s+[A-Za-z0-9-_]+`},
			wantAllowed:  []rune{'$'},
		},
		{
			name: "invalid rule",
			content: `enabled_rules:
  - unknown-rule
`,
			wantErr: "unknown rule",
		},
		{
			name: "normalizes enabled rules",
			content: `enabled_rules:
  - ' No-Sensitive-Data '
  - no-sensitive-data
  - ' ENGLISH-ONLY '
`,
			wantEnabled: []Rule{RuleNoSensitive, RuleEnglishOnly},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tmp := t.TempDir()
			path := filepath.Join(tmp, "mylinter.yaml")
			require.NoError(t, os.WriteFile(path, []byte(tc.content), 0o644))

			cfg, err := Load(path)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}

			require.NoError(t, err)
			if tc.wantEnabled != nil {
				assert.Equal(t, tc.wantEnabled, cfg.EnabledRules)
			}
			if tc.wantKeywords != nil {
				assert.Equal(t, tc.wantKeywords, cfg.SecretKeywords)
			}
			if tc.wantPatterns != nil {
				assert.Equal(t, tc.wantPatterns, cfg.SecretPatterns)
			}

			if tc.wantAllowed != nil {
				allowedSet := cfg.AllowedSymbolsSet()
				assert.Len(t, allowedSet, len(tc.wantAllowed))
				for _, r := range tc.wantAllowed {
					_, ok := allowedSet[r]
					assert.True(t, ok)
				}
			}
		})
	}
}

func TestLoadConfig_EmptyPathReturnsDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, []Rule{RuleLowercaseStart, RuleEnglishOnly, RuleNoSpecial, RuleNoSensitive}, cfg.EnabledRules)
}
