package geom_test

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestSliceFieldsAreSetWithNilIfEmpty(t *testing.T) {
	fset, files, info, pkg := typeCheckGeomPackage(t)

	sliceFields := make(map[*types.Var]bool)
	for _, name := range []string{
		"Point",
		"LineString",
		"Sequence",
		"Polygon",
		"MultiPoint",
		"MultiLineString",
		"MultiPolygon",
		"GeometryCollection",
	} {
		obj := pkg.Scope().Lookup(name)
		if obj == nil {
			t.Fatalf("type %s not found", name)
		}
		st, ok := obj.Type().Underlying().(*types.Struct)
		if !ok {
			t.Fatalf("type %s is not a struct", name)
		}
		for i := 0; i < st.NumFields(); i++ {
			if _, ok := st.Field(i).Type().Underlying().(*types.Slice); ok {
				sliceFields[st.Field(i)] = true
			}
		}
	}
	if len(sliceFields) == 0 {
		t.Fatal("no slice fields found")
	}

	nilIfEmpty := pkg.Scope().Lookup("nilIfEmpty")
	isAllowed := func(expr ast.Expr) bool {
		if id, ok := expr.(*ast.Ident); ok {
			return info.Uses[id] == types.Universe.Lookup("nil")
		}
		call, ok := expr.(*ast.CallExpr)
		if !ok {
			return false
		}
		fun := call.Fun
		if idx, ok := fun.(*ast.IndexExpr); ok {
			fun = idx.X
		}
		id, ok := fun.(*ast.Ident)
		return ok && nilIfEmpty != nil && info.Uses[id] == nilIfEmpty
	}
	check := func(field *types.Var, value ast.Expr, pos token.Pos) {
		if sliceFields[field] && !isAllowed(value) {
			t.Errorf("%s: field %s must be set to nil or nilIfEmpty(...)",
				fset.Position(pos), field.Name())
		}
	}

	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CompositeLit:
				st, ok := info.TypeOf(node).Underlying().(*types.Struct)
				if !ok {
					return true
				}
				for i, elt := range node.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						field, _ := info.Uses[kv.Key.(*ast.Ident)].(*types.Var)
						check(field, kv.Value, kv.Value.Pos())
					} else {
						check(st.Field(i), elt, elt.Pos())
					}
				}
			case *ast.AssignStmt:
				for i, lhs := range node.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					selection, ok := info.Selections[sel]
					if !ok || selection.Kind() != types.FieldVal {
						continue
					}
					// The value is left nil when the right-hand side is a
					// single call returning multiple values.
					var value ast.Expr
					if len(node.Lhs) == len(node.Rhs) {
						value = node.Rhs[i]
					}
					check(selection.Obj().(*types.Var), value, lhs.Pos())
				}
			}
			return true
		})
	}
}

func typeCheckGeomPackage(t *testing.T) (*token.FileSet, []*ast.File, *types.Info, *types.Package) {
	t.Helper()
	buildPkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range buildPkg.GoFiles {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("github.com/peterstace/simplefeatures/geom", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return fset, files, info, pkg
}
