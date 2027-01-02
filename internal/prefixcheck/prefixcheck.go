//go:build go1.28

// Package prefixcheck validates constant prefixes used by TypeID instantiations.
package prefixcheck

import (
	"go/analysis"
	"go/ast"
	"go/constant"
	"go/types"

	"github.com/sumup/typeid/internal/idprefix"
)

// Analyzer checks local Prefix methods used by Sortable and Random.
var Analyzer = &analysis.Analyzer{
	Name: "typeidprefix",
	Doc:  "check constant TypeID prefixes against the runtime validation rules",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	// Resolve instantiations first so that unused and unrelated Prefix methods
	// are ignored and a prefix shared by several IDs is checked only once.
	used := make(map[*types.Func]bool)
	for _, inst := range pass.TypesInfo.Instances {
		t, ok := types.Unalias(inst.Type).(*types.Named)
		if !ok || t.Obj().Pkg() == nil || t.Obj().Pkg().Path() != "github.com/sumup/typeid" {
			continue
		}
		if t.Obj().Name() != "Sortable" && t.Obj().Name() != "Random" {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(t.TypeArgs().At(0), false, pass.Pkg, "Prefix")
		if fn, ok := obj.(*types.Func); ok {
			used[fn.Origin()] = true
		}
	}
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "Prefix" || fn.Body == nil {
				continue
			}
			method, _ := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if !used[method] {
				continue
			}
			checkReturns(pass, fn.Body)
		}
	}
	return nil, nil
}

func checkReturns(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested {
			return false
		}
		ret, ok := node.(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return true
		}
		arg := ret.Results[0]
		value := pass.TypesInfo.Types[arg].Value
		if value != nil && value.Kind() == constant.String {
			if err := idprefix.Validate(constant.StringVal(value)); err != nil {
				pass.ReportRangef(arg, "%s", err)
			}
		}
		return true
	})
}
