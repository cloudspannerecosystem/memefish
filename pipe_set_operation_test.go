package memefish_test

import (
	"testing"

	"github.com/cloudspannerecosystem/memefish"
	"github.com/cloudspannerecosystem/memefish/ast"
)

func TestPipeSetOperationEnd(t *testing.T) {
	for _, tt := range []struct {
		op, suffix, sql string
	}{
		{"|> UNION ALL (SELECT 1),", "", "|> UNION ALL (SELECT 1)"},
		{"|> INTERSECT DISTINCT (SELECT 1), (SELECT 2),", "", "|> INTERSECT DISTINCT (SELECT 1), (SELECT 2)"},
		{"|> EXCEPT DISTINCT (SELECT 1) /* before */,", " /* after */ |> LIMIT 1", "|> EXCEPT DISTINCT (SELECT 1)"},
		{"|> UNION DISTINCT (SELECT 1), (SELECT 2)", "", "|> UNION DISTINCT (SELECT 1), (SELECT 2)"},
	} {
		t.Run(tt.op, func(t *testing.T) {
			src := "FROM T " + tt.op + tt.suffix
			stmt, err := memefish.ParseQuery("", src)
			if err != nil {
				t.Fatal(err)
			}
			op := stmt.Query.(*ast.Query).PipeOperators[0]
			if got := src[op.Pos():op.End()]; got != tt.op {
				t.Errorf("operator span = %q, want %q", got, tt.op)
			}
			if got := src[stmt.Pos():stmt.End()]; got != src {
				t.Errorf("statement span = %q, want %q", got, src)
			}
			if got := op.SQL(); got != tt.sql {
				t.Errorf("SQL() = %q, want %q", got, tt.sql)
			}
		})
	}
}
