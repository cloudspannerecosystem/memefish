package memefish_test

import (
	"testing"

	"github.com/cloudspannerecosystem/memefish"
)

func TestParseStatementsPipeRenameTrailingCommaBeforeSemicolon(t *testing.T) {
	const sql = "FROM Singers |> RENAME FirstName given_name"
	const input = sql + " /* before */,;"

	stmts, err := memefish.ParseStatements("", input)
	if err != nil {
		t.Fatalf("ParseStatements() error = %v, want nil", err)
	}
	if len(stmts) != 1 {
		t.Fatalf("ParseStatements() statements = %d, want 1", len(stmts))
	}
	if got, want := input[stmts[0].Pos():stmts[0].End()], input[:len(input)-1]; got != want {
		t.Errorf("statement span = %q, want %q", got, want)
	}
	if got := stmts[0].SQL(); got != sql {
		t.Errorf("ParseStatements() SQL() = %q, want %q", got, sql)
	}
}
