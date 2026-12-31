package memefish_test

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"strconv"
	"testing"

	"github.com/cloudspannerecosystem/memefish/char"
	"github.com/cloudspannerecosystem/memefish/token"
)

// A keyword check with the wrong token kind compiles but never matches.
// Check literal arguments in the parser against the lexer's keyword list.
func TestParserKeywords(t *testing.T) {
	fset := gotoken.NewFileSet()
	file, err := parser.ParseFile(fset, "parser.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	check := func(expr ast.Expr, byKind bool) {
		lit, ok := expr.(*ast.BasicLit)
		if !ok || lit.Kind != gotoken.STRING {
			return
		}
		word, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Fatal(err)
		}
		if word == "" || !char.IsIdentStart(word[0]) {
			return // punctuation
		}
		if byKind {
			if _, ok := token.KeywordsMap[token.TokenKind(word)]; !ok {
				t.Errorf("%s: %q is not a reserved token kind; use an uppercase keyword or a pseudo-keyword check", fset.Position(lit.Pos()), word)
			}
		} else if token.IsKeyword(word) {
			t.Errorf("%s: %q is reserved; use Token.Kind or expect", fset.Position(lit.Pos()), word)
		}
	}
	isKind := func(expr ast.Expr) bool {
		sel, ok := expr.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "Kind"
	}

	for node := range ast.Preorder(file) {
		switch n := node.(type) {
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || len(n.Args) != 1 {
				continue
			}
			switch sel.Sel.Name {
			case "expect":
				check(n.Args[0], true)
			case "IsKeywordLike", "expectKeywordLike":
				check(n.Args[0], false)
			}
		case *ast.BinaryExpr:
			if n.Op != gotoken.EQL && n.Op != gotoken.NEQ {
				continue
			}
			if isKind(n.X) {
				check(n.Y, true)
			} else if isKind(n.Y) {
				check(n.X, true)
			}
		case *ast.SwitchStmt:
			if !isKind(n.Tag) {
				continue
			}
			for _, clause := range n.Body.List {
				for _, expr := range clause.(*ast.CaseClause).List {
					check(expr, true)
				}
			}
		}
	}
}
