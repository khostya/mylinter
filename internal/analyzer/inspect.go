package analyzer

import (
	"go/ast"
	"strings"

	"github.com/khostya/mylinter/internal/config"
	"github.com/khostya/mylinter/internal/extract"
	"github.com/khostya/mylinter/internal/rules"
	"golang.org/x/tools/go/analysis"
)

type inspectContext struct {
	pass             *analysis.Pass
	cfg              config.Config
	sensitiveChecker *rules.SensitiveChecker
	allowedSymbols   map[rune]struct{}
}

type messageCheck func(string) (bool, string)

func (c inspectContext) inspectNode(node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return true
	}

	c.inspectCall(call)
	return true
}

func (c inspectContext) inspectCall(call *ast.CallExpr) {
	match, ok := matchLogCall(c.pass.TypesInfo, call)
	if !ok {
		return
	}

	rawMessage, message, ok := c.extractMessage(match.MessageExpr)
	if !ok {
		return
	}

	c.applyRules(match.MessageExpr, rawMessage, message)
}

func (c inspectContext) extractMessage(expr ast.Expr) (string, string, bool) {
	result := extract.Extract(c.pass, expr)
	rawMessage := result.Text
	message := strings.TrimSpace(rawMessage)
	if message == "" {
		return "", "", false
	}

	return rawMessage, message, true
}

func (c inspectContext) applyRules(expr ast.Expr, rawMessage, message string) {
	c.checkLowercaseStart(expr, rawMessage, message)
	c.runRule(expr, config.RuleEnglishOnly, message, rules.CheckEnglishOnly)
	c.runRule(expr, config.RuleNoSpecial, message, func(msg string) (bool, string) {
		return rules.CheckAllowedMessageSymbol(msg, c.allowedSymbols)
	})
	c.runRule(expr, config.RuleNoSensitive, message, c.sensitiveChecker.Check)
}

func (c inspectContext) runRule(expr ast.Expr, rule config.Rule, message string, check messageCheck) {
	if !c.cfg.Enabled(rule) {
		return
	}

	if passed, reason := check(message); !passed {
		report(c.pass, expr, rule, reason)
	}
}

func (c inspectContext) checkLowercaseStart(expr ast.Expr, rawMessage, message string) {
	if !c.cfg.Enabled(config.RuleLowercaseStart) {
		return
	}

	if passed, reason := rules.CheckLowercaseStart(message); !passed {
		reportLowercase(c.pass, expr, reason, rawMessage)
	}
}
