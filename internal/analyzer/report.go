package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"unicode"

	"github.com/khostya/mylinter/internal/config"

	"golang.org/x/tools/go/analysis"
)

func report(pass *analysis.Pass, expr ast.Expr, rule config.Rule, reason string) {
	pass.Report(analysis.Diagnostic{
		Pos:     expr.Pos(),
		End:     expr.End(),
		Message: fmt.Sprintf("%s: %s", string(rule), reason),
	})
}

func reportLowercase(pass *analysis.Pass, expr ast.Expr, reason, current string) {
	diag := analysis.Diagnostic{
		Pos:     expr.Pos(),
		End:     expr.End(),
		Message: fmt.Sprintf("%s: %s", string(config.RuleLowercaseStart), reason),
	}

	if fix, ok := buildLowercaseFix(expr, current); ok {
		diag.SuggestedFixes = []analysis.SuggestedFix{fix}
	}

	pass.Report(diag)
}

func buildLowercaseFix(expr ast.Expr, current string) (analysis.SuggestedFix, bool) {
	lit, ok := unwrapParen(expr).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return analysis.SuggestedFix{}, false
	}

	if _, err := strconv.Unquote(lit.Value); err != nil {
		return analysis.SuggestedFix{}, false
	}

	lowercased, changed := lowercaseFirstLetter(current)
	if !changed {
		return analysis.SuggestedFix{}, false
	}

	replacement := strconv.Quote(lowercased)
	if replacement == lit.Value {
		return analysis.SuggestedFix{}, false
	}

	return analysis.SuggestedFix{
		Message: "lowercase log message",
		TextEdits: []analysis.TextEdit{
			{
				Pos:     lit.Pos(),
				End:     lit.End(),
				NewText: []byte(replacement),
			},
		},
	}, true
}

func lowercaseFirstLetter(message string) (string, bool) {
	runes := []rune(message)
	for i, r := range runes {
		if !unicode.IsLetter(r) {
			continue
		}

		lower := unicode.ToLower(r)
		if lower == r {
			return message, false
		}

		runes[i] = lower
		return string(runes), true
	}

	return message, false
}
