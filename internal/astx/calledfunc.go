package astx

import (
	"go/ast"
	"go/types"
)

func CalledFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	if info == nil || call == nil {
		return nil
	}

	switch fn := call.Fun.(type) {
	case *ast.Ident:
		if obj, ok := info.Uses[fn].(*types.Func); ok {
			return obj
		}
	case *ast.SelectorExpr:
		if sel := info.Selections[fn]; sel != nil {
			if obj, ok := sel.Obj().(*types.Func); ok {
				return obj
			}
		}
		if obj, ok := info.Uses[fn.Sel].(*types.Func); ok {
			return obj
		}
	}

	return nil
}
