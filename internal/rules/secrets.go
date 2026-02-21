package rules

import (
	"fmt"
	"regexp"
	"strings"
)

type SensitiveChecker struct {
	keywords []string
	patterns []compiledPattern
}

type compiledPattern struct {
	raw string
	re  *regexp.Regexp
}

func NewSensitiveChecker(keywords, patterns []string) (*SensitiveChecker, error) {
	checker := &SensitiveChecker{
		keywords: append([]string(nil), keywords...),
	}

	for _, raw := range patterns {
		re, err := regexp.Compile(raw)
		if err != nil {
			return nil, fmt.Errorf("compile pattern %q: %w", raw, err)
		}
		checker.patterns = append(checker.patterns, compiledPattern{raw: raw, re: re})
	}

	return checker, nil
}

func (c *SensitiveChecker) Check(message string) (bool, string) {
	lowered := strings.ToLower(message)
	for _, keyword := range c.keywords {
		if containsKeywordToken(lowered, keyword) {
			return false, fmt.Sprintf("message may expose sensitive data: %q", keyword)
		}
	}

	for _, pattern := range c.patterns {
		if pattern.re.MatchString(message) {
			return false, fmt.Sprintf("message may expose sensitive data (pattern: %q)", pattern.raw)
		}
	}

	return true, ""
}

func containsKeywordToken(message, keyword string) bool {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return false
	}

	words := strings.Fields(message)
	for _, word := range words {
		if len(word) < len(keyword) {
			continue
		}

		if word == keyword {
			return true
		}

		if strings.HasPrefix(word, keyword) &&
			(word[len(keyword)] == ':' || word[len(keyword)] == '=') {
			return true
		}
	}

	return false
}
