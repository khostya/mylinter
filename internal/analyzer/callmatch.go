package analyzer

import (
	"go/ast"
	"go/types"

	"github.com/khostya/mylinter/internal/astx"
)

type CallMatch struct {
	MessageExpr ast.Expr
}

func matchLogCall(passTypes *types.Info, call *ast.CallExpr) (CallMatch, bool) {
	obj := astx.CalledFunc(passTypes, call)
	if obj == nil {
		return CallMatch{}, false
	}

	sig, ok := obj.Type().(*types.Signature)
	if !ok {
		return CallMatch{}, false
	}

	idx, ok := messageArgIndex(obj, sig)
	if !ok || idx < 0 || idx >= len(call.Args) {
		return CallMatch{}, false
	}

	return CallMatch{MessageExpr: call.Args[idx]}, true
}

func messageArgIndex(obj *types.Func, sig *types.Signature) (int, bool) {
	name := obj.Name()

	if sig.Recv() == nil {
		if obj.Pkg() == nil || obj.Pkg().Path() != "log/slog" {
			return 0, false
		}
		return slogMessageArgIndex(name)
	}

	recv := sig.Recv().Type()
	switch {
	case isNamedType(recv, "log/slog", "Logger"):
		return slogMessageArgIndex(name)
	case isNamedType(recv, "go.uber.org/zap", "Logger"):
		if isLevel(name) {
			return 0, true
		}
	case isNamedType(recv, "go.uber.org/zap", "SugaredLogger"):
		if isLevel(name) || isSugaredFormat(name) {
			return 0, true
		}
	}

	return 0, false
}

func isNamedType(t types.Type, pkgPath, name string) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Name() == name && obj.Pkg().Path() == pkgPath
}

func isLevel(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error":
		return true
	default:
		return false
	}
}

func slogMessageArgIndex(name string) (int, bool) {
	switch name {
	case "Debug", "Info", "Warn", "Error":
		return 0, true
	case "DebugContext", "InfoContext", "WarnContext", "ErrorContext":
		return 1, true
	default:
		return 0, false
	}
}

func isSugaredFormat(name string) bool {
	switch name {
	case "Debugf", "Infof", "Warnf", "Errorf":
		return true
	default:
		return false
	}
}
