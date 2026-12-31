package memefish_test

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/k0kubun/pp/v3"
	"github.com/pmezard/go-difflib/difflib"

	"github.com/cloudspannerecosystem/memefish"
	"github.com/cloudspannerecosystem/memefish/ast"
	"github.com/cloudspannerecosystem/memefish/token"
)

var update = flag.Bool("update-snapshots", false, "update snapshot files")

func TestMain(m *testing.M) {
	flag.Parse()
	// testParser clears each snapshot directory before Go filters the fixture subtests.
	if *update && (flag.Lookup("test.run").Value.String() != "" || flag.Lookup("test.skip").Value.String() != "") {
		fmt.Fprintln(os.Stderr, "-update-snapshots cannot be used with -run or -skip; run make update-snapshots without filters")
		os.Exit(2)
	}
	os.Exit(m.Run())
}

func TestFilteredSnapshotUpdate(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Neither child should run this test again, even if the guard regresses.
	for _, filter := range []string{"-test.run=^TestParseQuery$/one", "-test.skip=^" + t.Name() + "$"} {
		t.Run(filter, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "testdata", "snapshots", "query", "two.sql.txt")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("keep"), 0644); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(exe, "-update-snapshots", filter)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err == nil || !bytes.Contains(out, []byte("make update-snapshots")) {
				t.Errorf("expected update to be rejected with instructions, got %v: %s", err, out)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != "keep" {
				t.Errorf("unrelated snapshot changed: got %q, %v", got, err)
			}
		})
	}
}

func errorMessages(err error) []string {
	list, ok := err.(memefish.MultiError)
	if !ok {
		return nil
	}
	msgs := make([]string, 0, len(list))
	for _, e := range list {
		msgs = append(msgs, e.Message)
	}
	return msgs
}

func errorMessagesWithin(err error, input string, end token.Pos) []string {
	list, ok := err.(memefish.MultiError)
	if !ok {
		return nil
	}
	trailingJunk := strings.TrimSpace(input[min(int(end), len(input)):]) != ""
	msgs := make([]string, 0, len(list))
	for _, e := range list {
		if e.Position.Pos <= end || !trailingJunk {
			msgs = append(msgs, e.Message)
		}
	}
	return msgs
}

type selectAsShape struct {
	Select   string
	Kind     string
	TypePath []string
}

func selectAsShapes(node ast.Node) []selectAsShape {
	var shapes []selectAsShape
	ast.Inspect(node, func(node ast.Node) bool {
		var as ast.SelectAs
		switch n := node.(type) {
		case *ast.Select:
			as = n.As
		case *ast.PipeSelect:
			as = n.As
		}
		if as == nil {
			return true
		}

		shape := selectAsShape{Select: fmt.Sprintf("%T", node), Kind: fmt.Sprintf("%T", as)}
		if named, ok := as.(*ast.AsTypeName); ok {
			for _, ident := range named.TypeName.Path {
				shape.TypePath = append(shape.TypePath, ident.Name)
			}
		}
		shapes = append(shapes, shape)
		return true
	})
	return shapes
}

type pathVisitor struct {
	f    func(path string, node ast.Node) bool
	path string
}

func (v *pathVisitor) Visit(node ast.Node) ast.Visitor {
	ok := v.f(v.path, node)
	if !ok {
		return nil
	}

	return &pathVisitor{
		f:    v.f,
		path: v.path,
	}
}

func (v *pathVisitor) VisitMany(nodes []ast.Node) ast.Visitor {
	return v
}

func (v *pathVisitor) Field(name string) ast.Visitor {
	return &pathVisitor{
		f:    v.f,
		path: fmt.Sprintf("%s.%s", v.path, name),
	}
}

func (v *pathVisitor) Index(index int) ast.Visitor {
	return &pathVisitor{
		f:    v.f,
		path: fmt.Sprintf("%s[%d]", v.path, index),
	}
}

// Keep the shared check here: make update-snapshots compiles only parser_test.go.
func requireSafeNode(t *testing.T, node ast.Node) string {
	t.Helper()
	if node == nil {
		t.Fatal("parser returned a nil AST")
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unsafe parser result %T: %v", node, r)
		}
	}()
	_ = node.Pos()
	_ = node.End()
	ast.Inspect(node, func(ast.Node) bool { return true })
	return node.SQL()
}

func checkNodeRanges(t *testing.T, node ast.Node, sourceLen int) {
	t.Helper()
	ast.Walk(node, &pathVisitor{
		path: "root",
		f: func(path string, node ast.Node) bool {
			// Recovery nodes can have empty ranges, but must stay within the source.
			pos, end := node.Pos(), node.End()
			if pos < 0 || end < pos || end > token.Pos(sourceLen) {
				t.Fatalf("%s (%T): invalid range [%d, %d) for %d-byte source", path, node, pos, end, sourceLen)
			}
			return true
		},
	})
}

func testParser(t *testing.T, inputPath, snapshotPath string, parse func(p *memefish.Parser) (ast.Node, error)) {
	if *update {
		_, err := os.Stat(snapshotPath)
		if err == nil {
			err = os.RemoveAll(snapshotPath)
			if err != nil {
				log.Fatalf("error on remove snapshot path: %v", err)
			}
		}
		err = os.MkdirAll(snapshotPath, 0777)
		if err != nil {
			log.Fatalf("error on create snapshot path: %v", err)
		}
	}

	inputs, err := os.ReadDir(inputPath)
	if err != nil {
		t.Fatalf("error on reading input path: %v", err)
	}

	for _, in := range inputs {
		bad := strings.HasPrefix(in.Name(), "!bad_")
		t.Run(in.Name(), func(t *testing.T) {
			t.Parallel()

			inputFilePath := filepath.Join(inputPath, in.Name())
			b, err := os.ReadFile(inputFilePath)
			if err != nil {
				t.Fatalf("error on reading input file: %v", err)
			}

			p := &memefish.Parser{
				Lexer: &memefish.Lexer{
					File: &token.File{FilePath: inputFilePath, Buffer: string(b)},
				},
			}

			node, err := parse(p)
			parseErr := err
			s1 := requireSafeNode(t, node)
			checkNodeRanges(t, node, len(b))

			pprinter := pp.New()
			pprinter.SetColoringEnabled(false)
			pprinter.SetOmitEmpty(true)

			var buf bytes.Buffer

			fmt.Fprintf(&buf, "--- %s\n", in.Name())
			fmt.Fprint(&buf, string(b))
			fmt.Fprintln(&buf)

			if err != nil {
				list, ok := err.(memefish.MultiError)
				if bad && ok {
					fmt.Fprintf(&buf, "--- Error\n%s\n\n", list.FullError())
				} else {
					t.Errorf("unexpected error: %v", err)
				}
			} else {
				if bad {
					t.Errorf("error is expected, but parsing succeeded")
				}
			}

			// pos/end test
			if !bad {
				ok := true

				ast.Walk(node, &pathVisitor{
					path: "",
					f: func(path string, node ast.Node) bool {
						if !ok {
							return false
						}

						if node.Pos().Invalid() {
							t.Errorf("pos must be valid, but got invalid on %v: %v", path, node.SQL())
							ok = false
							return false
						}

						if node.End().Invalid() {
							t.Errorf("end must be valid, but got invalid on %v: %v", path, node.SQL())
							ok = false
							return false
						}

						if node.End() <= node.Pos() {
							t.Errorf("pos must be smaller than end, but got pos: %v, end: %v on %v: %v", node.Pos(), node.End(), path, node.SQL())
							ok = false
							return false
						}

						// FIXME: The fields of `CreateTable` are not ordered by position for now,
						// so we skips to check the order of positions of `CreateTable` fields.
						_, isCreateTable := node.(*ast.CreateTable)

						lastEnd := token.InvalidPos
						ast.Walk(node, &pathVisitor{
							path: path,
							f: func(childPath string, child ast.Node) bool {
								if !ok {
									return false
								}

								if node == child {
									return true
								}

								if child.Pos() < lastEnd {
									if !isCreateTable {
										t.Errorf("pos must be larger or equal than end of last node pos %v, but got pos: %v on %v: %v", lastEnd, child.Pos(), childPath, child.SQL())
									} else {
										t.Logf("pos must be larger or equal than end of last node pos %v, but got pos: %v on %v: %v", lastEnd, child.Pos(), childPath, child.SQL())
									}
									ok = false
									return false
								}
								lastEnd = child.End()

								if child.Pos() < node.Pos() || node.End() < child.End() {
									t.Errorf("child position must be in node position [%v, %v], but got [%v, %v] on %v: %v", node.Pos(), node.End(), child.Pos(), child.End(), childPath, child.SQL())
									ok = false
								}

								return false
							},
						})

						return ok
					},
				})
			}

			fmt.Fprintf(&buf, "--- AST\n")
			_, _ = pprinter.Fprintln(&buf, node)
			fmt.Fprintln(&buf)

			fmt.Fprintf(&buf, "--- SQL\n")
			fmt.Fprintln(&buf, s1)

			// Check before updating snapshots, too: recovery is not a successful
			// round trip for a positive fixture.
			p1 := &memefish.Parser{
				Lexer: &memefish.Lexer{
					File: &token.File{FilePath: in.Name() + " (SQL)", Buffer: s1},
				},
			}
			node1, reparseErr := parse(p1)
			if !bad && reparseErr != nil {
				t.Fatalf("SQL() output failed to parse: %v\nSQL: %s", reparseErr, s1)
			}
			s2 := requireSafeNode(t, node1)
			checkNodeRanges(t, node1, len(s1))
			if s1 != s2 {
				t.Errorf("%q != %q", s1, s2)
			}

			// Idempotent SQL can still turn a named type into the AS VALUE modifier.
			if !bad && parseErr == nil {
				if diff := cmp.Diff(selectAsShapes(node), selectAsShapes(node1)); diff != "" {
					t.Errorf("SELECT AS changed on re-parsing the unparsed source (-before +after):\n%s", diff)
				}
			}

			// The unparsed source can only witness errors located within the
			// node; an error past its end (trailing tokens) is out of scope.
			want := errorMessagesWithin(parseErr, string(b), node.End())
			got := errorMessages(reparseErr)
			if !slices.Equal(want, got) {
				t.Errorf("error mismatch on re-parsing the unparsed source\nsource: %q\nwant errors: %q\ngot errors: %q", s1, want, got)
			}

			actual := buf.Bytes()

			if *update {
				t.Log("update " + in.Name() + ".txt")
				err = os.WriteFile(filepath.Join(snapshotPath, in.Name()+".txt"), buf.Bytes(), 0666)
				if err != nil {
					log.Fatalf("error on writing snapshot file: %v", err)
				}
				return
			}

			expected, err := os.ReadFile(filepath.Join(snapshotPath, in.Name()+".txt"))
			if err != nil {
				t.Fatalf("error on reading snapshot file: %v", err)
			}

			if !bytes.Equal(actual, expected) {
				diff := difflib.UnifiedDiff{
					A:       difflib.SplitLines(string(expected)),
					B:       difflib.SplitLines(string(actual)),
					Context: 5,
				}
				d, err := difflib.GetUnifiedDiffString(diff)
				if err != nil {
					t.Fatalf("error on diff: %v", err)
				}
				t.Error(d)
				return
			}
		})
	}
}

func TestParseQuery(t *testing.T) {
	inputPath := "./testdata/inputs/query"
	snapshotPath := "./testdata/snapshots/query"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseQuery()
	})
}

func TestParseDDL(t *testing.T) {
	inputPath := "./testdata/inputs/ddl"
	snapshotPath := "./testdata/snapshots/ddl"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseDDL()
	})
}

func TestParseDML(t *testing.T) {
	inputPath := "./testdata/inputs/dml"
	snapshotPath := "./testdata/snapshots/dml"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseDML()
	})
}

func TestParseExpr(t *testing.T) {
	inputPath := "./testdata/inputs/expr"
	snapshotPath := "./testdata/snapshots/expr"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseExpr()
	})
}

func TestParseStatement(t *testing.T) {
	inputPaths := []string{
		"./testdata/inputs/query",
		"./testdata/inputs/ddl",
		"./testdata/inputs/dml",
		"./testdata/inputs/gql",
		"./testdata/inputs/statement",
	}
	snapshotPath := "./testdata/snapshots/statement"

	for _, inputPath := range inputPaths {
		testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
			stmt, err := p.ParseStatement()
			if err != nil {
				return stmt, err
			}
			// Keep the separator outside any trailing line comment.
			stmts, err := memefish.ParseStatements(p.FilePath, p.Buffer+"\n; SELECT 1;")
			if err != nil {
				return stmt, fmt.Errorf("parsing with a following statement: %w", err)
			}
			if len(stmts) != 2 {
				return stmt, fmt.Errorf("parsing with a following statement: got %d statements, want 2", len(stmts))
			}
			if got, want := stmts[0].SQL(), stmt.SQL(); got != want {
				return stmt, fmt.Errorf("parsing with a following statement: SQL() = %q, want %q", got, want)
			}
			if got := stmts[1].SQL(); got != "SELECT 1" {
				return stmt, fmt.Errorf("unexpected following statement: %s", got)
			}
			return stmt, nil
		})
	}
}

func TestParseGQLQuery(t *testing.T) {
	inputPath := "./testdata/inputs/gql"
	snapshotPath := "./testdata/snapshots/gql"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseGQLQuery()
	})
}

func TestParseGQLGraphPattern(t *testing.T) {
	inputPath := "./testdata/inputs/gql_graph_pattern"
	snapshotPath := "./testdata/snapshots/gql_graph_pattern"

	testParser(t, inputPath, snapshotPath, func(p *memefish.Parser) (ast.Node, error) {
		return p.ParseGQLGraphPattern()
	})
}

func TestParseGQLGraphPatternMalformedReturnsBadNode(t *testing.T) {
	const input = "(a)-@"
	p := &memefish.Parser{
		Lexer: &memefish.Lexer{
			File: &token.File{Buffer: input},
		},
	}

	pattern, err := p.ParseGQLGraphPattern()
	if err == nil {
		t.Fatal("ParseGQLGraphPattern() error = nil, want error")
	}
	bad, ok := pattern.(*ast.BadGQLGraphPattern)
	if !ok {
		t.Fatalf("ParseGQLGraphPattern() pattern = %T, want *ast.BadGQLGraphPattern", pattern)
	}
	if got := bad.SQL(); got != input {
		t.Errorf("ParseGQLGraphPattern() SQL() = %q, want %q", got, input)
	}
	if bad.Pos() != 0 || bad.End() != token.Pos(len(input)) {
		t.Errorf("ParseGQLGraphPattern() range = [%d, %d), want [0, %d)", bad.Pos(), bad.End(), len(input))
	}
	ast.Inspect(bad, func(ast.Node) bool { return true })
}

func TestParseGQLGraphPatternFirstTokenLexerErrorReturnsBadNode(t *testing.T) {
	const input = `"foo`
	p := &memefish.Parser{
		Lexer: &memefish.Lexer{
			File: &token.File{Buffer: input},
		},
	}

	pattern, err := p.ParseGQLGraphPattern()
	if err == nil {
		t.Fatal("ParseGQLGraphPattern() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "unclosed string literal") {
		t.Fatalf("ParseGQLGraphPattern() error = %v, want unclosed string literal", err)
	}
	bad, ok := pattern.(*ast.BadGQLGraphPattern)
	if !ok {
		t.Fatalf("ParseGQLGraphPattern() pattern = %T, want *ast.BadGQLGraphPattern", pattern)
	}
	if got := bad.SQL(); got != input {
		t.Errorf("ParseGQLGraphPattern() SQL() = %q, want %q", got, input)
	}
	ast.Inspect(bad, func(ast.Node) bool { return true })

	p.Lexer = &memefish.Lexer{File: &token.File{Buffer: "(a)"}}
	pattern, err = p.ParseGQLGraphPattern()
	if err != nil {
		t.Fatalf("reused ParseGQLGraphPattern() error = %v, want nil", err)
	}
	if _, ok := pattern.(*ast.GQLGraphPattern); !ok {
		t.Fatalf("reused ParseGQLGraphPattern() pattern = %T, want *ast.GQLGraphPattern", pattern)
	}
}

func TestParseGQLGraphPatternHelperMalformedReturnsBadNode(t *testing.T) {
	const input = "(a) trailing"
	pattern, err := memefish.ParseGQLGraphPattern("", input)
	if err == nil {
		t.Fatal("ParseGQLGraphPattern() error = nil, want error")
	}
	bad, ok := pattern.(*ast.BadGQLGraphPattern)
	if !ok {
		t.Fatalf("ParseGQLGraphPattern() pattern = %T, want *ast.BadGQLGraphPattern", pattern)
	}
	if got := bad.SQL(); got != input {
		t.Errorf("ParseGQLGraphPattern() SQL() = %q, want %q", got, input)
	}
}
