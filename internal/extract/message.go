package extract

import (
	"go/ast"
	"go/constant"
	"go/token"
	"strconv"

	"github.com/khostya/mylinter/internal/astx"

	"golang.org/x/tools/go/analysis"
)

type Result struct {
	Text   string
	Static bool
}

func Extract(pass *analysis.Pass, expr ast.Expr) Result {
	return extract(pass, expr)
}

func extract(pass *analysis.Pass, expr ast.Expr) Result {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return extract(pass, e.X)
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return Result{}
		}
		text, err := strconv.Unquote(e.Value)
		if err != nil {
			return Result{}
		}
		return Result{Text: text, Static: true}
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return Result{}
		}
		left := extract(pass, e.X)
		right := extract(pass, e.Y)
		return Result{
			Text:   left.Text + right.Text,
			Static: left.Static && right.Static,
		}
	case *ast.CallExpr:
		if isFmtSprintf(pass, e) && len(e.Args) > 0 {
			return extract(pass, e.Args[0])
		}
	}

	if value, ok := stringConstant(pass, expr); ok {
		return Result{Text: value, Static: true}
	}

	return Result{}
}

func stringConstant(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	info, ok := pass.TypesInfo.Types[expr]
	if !ok || info.Value == nil || info.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(info.Value), true
}

func isFmtSprintf(pass *analysis.Pass, call *ast.CallExpr) bool {
	obj := astx.CalledFunc(pass.TypesInfo, call)
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == "fmt" && obj.Name() == "Sprintf"
}
