package poslang

import (
	"testing"

	"github.com/cloudspannerecosystem/memefish/token"
)

func TestPosDeref(t *testing.T) {
	const source = "*Optional + 1 || Fallback"
	expr, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if got := expr.Unparse(); got != source {
		t.Errorf("Unparse() = %q, want %q", got, source)
	}

	value := struct {
		Optional *token.Pos
		Fallback token.Pos
	}{Fallback: 10}
	if got := expr.EvalPos(value); got != 10 {
		t.Errorf("EvalPos() with nil = %d, want 10", got)
	}
	zero := token.Pos(0)
	value.Optional = &zero
	if got := expr.EvalPos(value); got != 1 {
		t.Errorf("EvalPos() with position zero = %d, want 1", got)
	}
}
