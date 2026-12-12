package astcatalog

import (
	"go/token"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestForwardInterfaceFields(t *testing.T) {
	structs, _, err := loadStructs(token.NewFileSet(), "testdata/forward.go", nil)
	if err != nil {
		t.Fatal(err)
	}

	want := []*FieldDef{
		{Name: "First", Type: NodeInterfaceType("Child")},
		{Name: "Rest", Type: &SliceType{Type: NodeInterfaceType("Child")}},
	}
	if diff := cmp.Diff(want, structs["Parent"].Fields); diff != "" {
		t.Errorf("Parent fields (-want +got):\n%s", diff)
	}
}
