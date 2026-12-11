package memefish_test

import (
	"slices"
	"testing"

	"github.com/cloudspannerecosystem/memefish"
	"github.com/cloudspannerecosystem/memefish/ast"
)

func TestSelectTrailingCommaSpan(t *testing.T) {
	for _, tt := range []struct {
		name, source, span, sql string
		selectSpans             []string
	}{
		{"select", "SELECT 1,", "SELECT 1,", "SELECT 1", []string{"SELECT 1,"}},
		{"semicolon", "SELECT 1,; SELECT 2;", "SELECT 1,", "SELECT 1", []string{"SELECT 1,"}},
		{"trivia", "SELECT 1 /* before */, -- after", "SELECT 1 /* before */,", "SELECT 1", []string{"SELECT 1 /* before */,"}},
		{"from", "SELECT 1, FROM T", "SELECT 1, FROM T", "SELECT 1 FROM T", []string{"SELECT 1, FROM T"}},
		{"subquery", "(SELECT 1,)", "(SELECT 1,)", "(SELECT 1)", []string{"SELECT 1,"}},
		{"pipe select", "FROM T |> SELECT 1,", "FROM T |> SELECT 1,", "FROM T |> SELECT 1", []string{"|> SELECT 1,"}},
		{"next pipe", "FROM T |> SELECT 1, |> LIMIT 1", "FROM T |> SELECT 1, |> LIMIT 1", "FROM T |> SELECT 1 |> LIMIT 1", []string{"|> SELECT 1,"}},
		{"no trailing comma", "SELECT 1, 2", "SELECT 1, 2", "SELECT 1, 2", []string{"SELECT 1, 2"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := memefish.ParseStatements("", tt.source)
			if err != nil || len(stmts) == 0 {
				t.Fatalf("ParseStatements(%q) = %d statements, %v", tt.source, len(stmts), err)
			}
			stmt := stmts[0]
			span := func(node ast.Node) string {
				t.Helper()
				pos, end := node.Pos(), node.End()
				if pos < 0 || end < pos || int(end) > len(tt.source) {
					t.Fatalf("%T range [%d, %d) is outside %q", node, pos, end, tt.source)
				}
				return tt.source[pos:end]
			}
			if got := span(stmt); got != tt.span {
				t.Errorf("statement span = %q, want %q", got, tt.span)
			}
			if got := stmt.SQL(); got != tt.sql {
				t.Errorf("SQL() = %q, want %q", got, tt.sql)
			}
			var gotSelectSpans []string
			ast.Inspect(stmt, func(node ast.Node) bool {
				switch node.(type) {
				case *ast.Select, *ast.PipeSelect:
					gotSelectSpans = append(gotSelectSpans, span(node))
				}
				return true
			})
			if !slices.Equal(gotSelectSpans, tt.selectSpans) {
				t.Errorf("SELECT spans = %q, want %q", gotSelectSpans, tt.selectSpans)
			}
		})
	}
}
