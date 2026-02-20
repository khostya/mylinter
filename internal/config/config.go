package config

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type Rule string

const (
	RuleLowercaseStart Rule = "lowercase-start"
	RuleEnglishOnly    Rule = "english-only"
	RuleNoSpecial      Rule = "no-special-symbols"
	RuleNoSensitive    Rule = "no-sensitive-data"
)

type Config struct {
	EnabledRules   []Rule   `yaml:"enabled_rules" json:"enabled_rules"`
	SecretKeywords []string `yaml:"secret_keywords" json:"secret_keywords"`
	SecretPatterns []string `yaml:"secret_patterns" json:"secret_patterns"`
	AllowedSymbols []string `yaml:"allowed_symbols" json:"allowed_symbols"`
}

func Default() Config {
	cfg := Config{
		EnabledRules:   allRules(),
		SecretKeywords: defaultSecretKeywords(),
	}
	cfg.Normalize()
	return cfg
}

func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		cfg := Default()
		return cfg, nil
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	cfg := Default()
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c *Config) Normalize() {
	c.EnabledRules = normalizeStringsToRules(c.EnabledRules)
	c.SecretKeywords = normalizeStrings(c.SecretKeywords, true)
	c.SecretPatterns = normalizeStrings(c.SecretPatterns, false)
	c.AllowedSymbols = normalizeStrings(c.AllowedSymbols, false)
}

func (c *Config) Enabled(rule Rule) bool {
	return slices.Contains(c.EnabledRules, rule)
}

func (c *Config) Validate() error {
	all := allRules()
	for _, rule := range c.EnabledRules {
		if !slices.Contains(all, rule) {
			return fmt.Errorf("unknown rule: %q", rule)
		}
	}

	return nil
}

func (c *Config) AllowedSymbolsSet() map[rune]struct{} {
	out := make(map[rune]struct{})
	for _, token := range c.AllowedSymbols {
		for _, r := range token {
			out[r] = struct{}{}
		}
	}
	return out
}

func normalizeStrings(values []string, forceLower bool) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(values))

	for _, item := range values {
		value := strings.TrimSpace(item)
		if forceLower {
			value = strings.ToLower(value)
		}
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}

	return out
}

func normalizeStringsToRules(values []Rule) []Rule {
	raw := make([]string, 0, len(values))
	for _, item := range values {
		raw = append(raw, string(item))
	}

	normalized := normalizeStrings(raw, true)
	out := make([]Rule, 0, len(normalized))
	for _, item := range normalized {
		out = append(out, Rule(item))
	}

	return out
}

func allRules() []Rule {
	return []Rule{
		RuleLowercaseStart,
		RuleEnglishOnly,
		RuleNoSpecial,
		RuleNoSensitive,
	}
}

func defaultSecretKeywords() []string {
	return []string{
		"password",
		"passwd",
		"pwd",
		"secret",
		"token",
		"api_key",
		"apikey",
		"authorization",
		"bearer",
		"private_key",
		"client_secret",
	}
}
