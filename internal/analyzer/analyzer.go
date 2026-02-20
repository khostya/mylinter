package analyzer

import (
	"errors"
	"fmt"
	"go/ast"

	"github.com/khostya/mylinter/internal/config"
	"github.com/khostya/mylinter/internal/rules"

	"golang.org/x/tools/go/analysis"
)

type options struct {
	fixedCfg *config.Config
}

type Option func(*options)

func WithConfig(cfg config.Config) Option {
	copyCfg := cfg
	copyCfg.Normalize()

	return func(o *options) {
		o.fixedCfg = &copyCfg
	}
}

func New(opts ...Option) *analysis.Analyzer {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	a := &analysis.Analyzer{
		Name: "mylinter",
		Doc:  "checks log messages for style and security issues",
		Run: func(pass *analysis.Pass) (any, error) {
			return nil, run(pass, *o)
		},
	}

	return a
}

func run(pass *analysis.Pass, opts options) error {
	if pass.TypesInfo == nil {
		return errors.New("types info is required")
	}

	cfg, err := resolveConfig(opts)
	if err != nil {
		return err
	}

	sensitiveChecker, err := rules.NewSensitiveChecker(cfg.SecretKeywords, cfg.SecretPatterns)
	if err != nil {
		return fmt.Errorf("init sensitive checker: %w", err)
	}

	ctx := inspectContext{
		pass:             pass,
		cfg:              cfg,
		sensitiveChecker: sensitiveChecker,
		allowedSymbols:   cfg.AllowedSymbolsSet(),
	}

	for _, file := range pass.Files {
		ast.Inspect(file, ctx.inspectNode)
	}
	return nil
}

func resolveConfig(opts options) (config.Config, error) {
	if opts.fixedCfg != nil {
		cfg := *opts.fixedCfg
		cfg.Normalize()
		if err := cfg.Validate(); err != nil {
			return config.Config{}, fmt.Errorf("validate fixed config: %w", err)
		}
		return cfg, nil
	}

	cfg := config.Default()
	if err := cfg.Validate(); err != nil {
		return config.Config{}, fmt.Errorf("validate default config: %w", err)
	}
	return cfg, nil
}

func unwrapParen(expr ast.Expr) ast.Expr {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}
		expr = paren.X
	}
}
