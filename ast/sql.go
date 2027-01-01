package ast

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cloudspannerecosystem/memefish/char"
	"github.com/cloudspannerecosystem/memefish/token"
)

// indentLevel is the whitespace indentation level.
// Currently, memefish does not perform pretty printing in general, it is only used by CreateTable.
// Note: The two-space indentation is the same as GetDatabaseDdl in an actual Spanner instance.
const indentLevel = 2

// indent is a whitespace indentation of indentLevel width.
// You should use this rather than using indentLevel directly.
var indent = strings.Repeat(" ", indentLevel)

// ================================================================================
//
// Helper functions for SQL()
// These functions are intended for use within this file only.
//
// ================================================================================

// sqlOpt outputs:
//
//	when node != nil: left + node.SQL() + right
//	else            : empty string
//
// This function corresponds to sqlOpt in ast.go
func sqlOpt[T interface {
	Node
	comparable
}](left string, node T, right string) string {
	var zero T
	if node == zero {
		return ""
	}
	return left + node.SQL() + right
}

// strOpt outputs:
//
//	when pred == true: s
//	else             : ""
//
// This function corresponds to {{if pred}}s{{end}} in ast.go
func strOpt(pred bool, s string) string {
	if pred {
		return s
	}
	return ""
}

// strIfElse outputs:
//
//	when pred == true: ifStr
//	else             : elseStr
//
// This function corresponds to {{if pred}}ifStr{{else}}elseStr{{end}} in ast.go
func strIfElse(pred bool, ifStr string, elseStr string) string {
	if pred {
		return ifStr
	}
	return elseStr
}

// sqlJoin outputs joined string of SQL() of all elems by sep.
// This function corresponds to sqlJoin in ast.go
func sqlJoin[T Node](elems []T, sep string) string {
	var b strings.Builder
	for i, r := range elems {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(r.SQL())
	}
	return b.String()
}

// formatBoolUpper formats bool value as uppercase.
func formatBoolUpper(b bool) string {
	return strings.ToUpper(strconv.FormatBool(b))
}

type prec int

const (
	precLit prec = iota
	precSelector
	precUnary
	precMulDiv
	precAddSub
	precBitShift
	precBitAnd
	precBitXor
	precBitOr
	precComparison
	precNot
	precAnd
	precOr
)

func exprPrec(e Expr) prec {
	switch e := e.(type) {
	case *BadExpr, *CallExpr, *CountStarExpr, *CastExpr, *ExtractExpr, *ReplaceFieldsExpr, *CaseExpr, *IfExpr, *ParenExpr, *ScalarSubQuery,
		*ArraySubQuery, *ExistsSubQuery, *ExistsGQLSubQuery, *ArrayGQLSubQuery, *ValueGQLSubQuery, *Param, *Ident, *Path, *ArrayLiteral, *TupleStructLiteral, *TypedStructLiteral,
		*TypelessStructLiteral, *NullLiteral, *BoolLiteral, *IntLiteral, *FloatLiteral, *StringLiteral, *BytesLiteral,
		*DateLiteral, *TimestampLiteral, *NumericLiteral, *JSONLiteral, *IntervalLiteralSingle, *IntervalLiteralRange,
		*NewConstructor, *BracedNewConstructor, *BracedConstructor, *WithExpr:
		return precLit
	case *IndexExpr, *SelectorExpr:
		return precSelector
	case *InExpr, *IsNullExpr, *IsBoolExpr, *IsUnknownExpr, *IsDistinctFromExpr, *IsSourceExpr, *IsDestinationExpr, *IsLabeledExpr, *BetweenExpr:
		return precComparison
	case *BinaryExpr:
		switch e.Op {
		case OpMul, OpDiv, OpConcat:
			return precMulDiv
		case OpAdd, OpSub:
			return precAddSub
		case OpBitLeftShift, OpBitRightShift:
			return precBitShift
		case OpBitAnd:
			return precBitAnd
		case OpBitXor:
			return precBitXor
		case OpBitOr:
			return precBitOr
		case OpEqual, OpNotEqual, OpLess, OpLessEqual, OpGreater, OpGreaterEqual, OpLike, OpNotLike:
			return precComparison
		case OpAnd:
			return precAnd
		case OpOr:
			return precOr
		}
	case *UnaryExpr:
		switch e.Op {
		case OpPlus, OpMinus, OpBitNot:
			return precUnary
		case OpNot:
			return precNot
		}
	}

	panic(fmt.Sprintf("exprPrec: unhandled expr type: %T", e))
}

func paren(p prec, e Expr) string {
	ep := exprPrec(e)
	if ep <= p {
		return e.SQL()
	} else {
		return "(" + e.SQL() + ")"
	}
}

// ================================================================================
//
// Bad Node
//
// ================================================================================

func (b *BadNode) SQL() string {
	var sql string
	for _, tok := range b.Tokens {
		if sql != "" && len(tok.Space) > 0 {
			sql += " "
		}
		sql += tok.Raw
	}
	return sql
}

func (b *BadStatement) SQL() string                  { return sqlOpt("", b.Hint, " ") + b.BadNode.SQL() }
func (b *BadQueryExpr) SQL() string                  { return b.BadNode.SQL() }
func (b *BadExpr) SQL() string                       { return b.BadNode.SQL() }
func (b *BadType) SQL() string                       { return b.BadNode.SQL() }
func (b *BadDDL) SQL() string                        { return b.BadNode.SQL() }
func (b *BadDML) SQL() string                        { return sqlOpt("", b.Hint, " ") + b.BadNode.SQL() }
func (b *BadGQLLinearQueryStatement) SQL() string    { return b.BadNode.SQL() }
func (b *BadGQLPrimitiveQueryStatement) SQL() string { return b.BadNode.SQL() }
func (b *BadGQLGraphPattern) SQL() string            { return b.BadNode.SQL() }

// ================================================================================
//
// SELECT
//
// ================================================================================

func (q *QueryStatement) SQL() string {
	return sqlOpt("", q.Hint, " ") + q.Query.SQL()
}

func (q *Query) SQL() string {
	return sqlOpt("", q.With, " ") +
		q.Query.SQL() +
		sqlOpt(" ", q.OrderBy, "") +
		sqlOpt(" ", q.Limit, "") +
		sqlOpt(" ", q.ForUpdate, "") +
		strOpt(len(q.PipeOperators) > 0, " ") +
		sqlJoin(q.PipeOperators, " ")
}

func (f *ForUpdate) SQL() string { return "FOR UPDATE" }

func (h *Hint) SQL() string {
	return "@{" + sqlJoin(h.Records, ", ") + "}"
}

func (h *HintRecord) SQL() string {
	return h.Key.SQL() + "=" + h.Value.SQL()
}

func (w *With) SQL() string {
	return "WITH " + sqlJoin(w.CTEs, ", ")
}

func (c *CTE) SQL() string {
	return c.Name.SQL() + " AS (" + c.QueryExpr.SQL() + ")"
}

func (s *Select) SQL() string {
	return "SELECT " +
		strOpt(s.AllOrDistinct != "", string(s.AllOrDistinct)+" ") +
		sqlOpt("", s.As, " ") +
		sqlJoin(s.Results, ", ") +
		sqlOpt(" ", s.From, "") +
		sqlOpt(" ", s.Where, "") +
		sqlOpt(" ", s.GroupBy, "") +
		sqlOpt(" ", s.Having, "")
}

func (a *AsStruct) SQL() string { return "AS STRUCT" }

func (a *AsValue) SQL() string { return "AS VALUE" }

func (a *AsTypeName) SQL() string {
	path := a.TypeName.Path
	if len(path) == 1 && strings.EqualFold(path[0].Name, "VALUE") {
		return "AS `" + path[0].Name + "`"
	}
	return "AS " + a.TypeName.SQL()
}

func (f *FromQuery) SQL() string {
	return f.From.SQL()
}

func (c *CompoundQuery) SQL() string {
	return sqlJoin(c.Queries, " "+string(c.Op)+" "+strOpt(c.AllOrDistinct != "", string(c.AllOrDistinct)+" "))
}

func (s *SubQuery) SQL() string {
	return "(" + s.Query.SQL() + ")"
}

func (s *StarModifierExcept) SQL() string { return "EXCEPT (" + sqlJoin(s.Columns, ", ") + ")" }

func (s *StarModifierReplaceItem) SQL() string { return s.Expr.SQL() + " AS " + s.Name.SQL() }

func (s *StarModifierReplace) SQL() string { return "REPLACE (" + sqlJoin(s.Columns, ", ") + ")" }

func (s *Star) SQL() string {
	return "*" + sqlOpt(" ", s.Except, "") + sqlOpt(" ", s.Replace, "")
}

func (s *DotStar) SQL() string {
	return s.Expr.SQL() + sepBeforeDot(s.Expr) + ".*" + sqlOpt(" ", s.Except, "") + sqlOpt(" ", s.Replace, "")
}

func (a *Alias) SQL() string {
	return a.Expr.SQL() + " " + a.As.SQL()
}

func (a *AsAlias) SQL() string {
	return strOpt(!a.As.Invalid(), "AS ") + a.Alias.SQL()
}

func (e *ExprSelectItem) SQL() string {
	return e.Expr.SQL()
}

func (f *From) SQL() string {
	return "FROM " + f.Source.SQL()
}

func (w *Where) SQL() string {
	return "WHERE " + w.Expr.SQL()
}

func (g *GroupBy) SQL() string {
	return "GROUP " + sqlOpt("", g.Hint, " ") + "BY " + sqlJoin(g.Exprs, ", ")
}

func (h *Having) SQL() string {
	return "HAVING " + h.Expr.SQL()
}

func (o *OrderBy) SQL() string {
	return "ORDER BY " + sqlJoin(o.Items, ", ")
}

func (o *OrderByItem) SQL() string {
	return o.Expr.SQL() +
		sqlOpt(" ", o.Collate, "") +
		strOpt(o.Dir != "", " "+string(o.Dir))
}

func (c *Collate) SQL() string {
	return "COLLATE " + c.Value.SQL()
}

func (l *Limit) SQL() string {
	return "LIMIT " + l.Count.SQL() +
		sqlOpt(" ", l.Offset, "")
}

func (o *Offset) SQL() string {
	return "OFFSET " + o.Value.SQL()
}

// ================================================================================
//
// Pipe Operators
//
// ================================================================================

func (p *PipeSelect) SQL() string {
	return "|> SELECT " + strOpt(p.AllOrDistinct != "", string(p.AllOrDistinct)+" ") + sqlOpt("", p.As, " ") + sqlJoin(p.Results, ", ")
}

func (p *PipeWhere) SQL() string {
	return "|> WHERE " + p.Expr.SQL()
}

func (p *PipeAs) SQL() string { return "|> AS " + p.Alias.SQL() }

func (p *PipeDrop) SQL() string { return "|> DROP " + sqlJoin(p.Columns, ", ") }

func (p *PipeSet) SQL() string { return "|> SET " + sqlJoin(p.Items, ", ") }

func (p *PipeSetItem) SQL() string { return p.Column.SQL() + " = " + p.Expr.SQL() }

func (p *PipeLimit) SQL() string {
	return "|> LIMIT " + p.Count.SQL() + sqlOpt(" ", p.Offset, "")
}

// ================================================================================
//
// JOIN
//
// ================================================================================

func (u *Unnest) SQL() string {
	return "UNNEST(" + u.Expr.SQL() + ")" +
		sqlOpt("", u.Hint, "") +
		sqlOpt(" ", u.As, "") +
		sqlOpt(" ", u.WithOffset, "") +
		sqlOpt(" ", u.Sample, "")
}

func (w *WithOffset) SQL() string {
	return "WITH OFFSET" + sqlOpt(" ", w.As, "")
}

func (t *TableName) SQL() string {
	return t.Table.SQL() +
		sqlOpt(" ", t.Hint, "") +
		sqlOpt(" ", t.As, "") +
		sqlOpt(" ", t.Sample, "")
}

func (e *PathTableExpr) SQL() string {
	return e.Path.SQL() +
		sqlOpt("", e.Hint, "") +
		sqlOpt(" ", e.As, "") +
		sqlOpt(" ", e.WithOffset, "") +
		sqlOpt(" ", e.Sample, "")
}

func (s *SubQueryTableExpr) SQL() string {
	return "(" + s.Query.SQL() + ")" +
		sqlOpt(" ", s.As, "") +
		sqlOpt(" ", s.Sample, "")
}

func (p *ParenTableExpr) SQL() string {
	return "(" + p.Source.SQL() + ")" +
		sqlOpt(" ", p.Sample, "")
}

func (j *Join) SQL() string {
	return j.Left.SQL() +
		strOpt(j.Op != CommaJoin, " ") +
		string(j.Op) + strOpt(j.Op != CommaJoin, strOpt(j.Method != "", " "+string(j.Method))+" JOIN") + " " +
		sqlOpt("", j.Hint, " ") +
		j.Right.SQL() +
		sqlOpt(" ", j.Cond, "")
}

func (o *On) SQL() string {
	return "ON " + o.Expr.SQL()
}

func (u *Using) SQL() string {
	return "USING (" + sqlJoin(u.Idents, ", ") + ")"
}

func (t *TableSample) SQL() string {
	return "TABLESAMPLE " + string(t.Method) + " " + t.Size.SQL()
}

func (t *TableSampleSize) SQL() string {
	return "(" + t.Value.SQL() + " " + string(t.Unit) + ")"
}

// ================================================================================
//
// Expr
//
// ================================================================================

func (b *BinaryExpr) SQL() string {
	p := exprPrec(b)

	return paren(p, b.Left) +
		" " + string(b.Op) + " " +
		paren(p, b.Right)
}

func (u *UnaryExpr) SQL() string {
	p := exprPrec(u)
	expr := paren(p, u.Expr)
	return string(u.Op) + strOpt(u.Op == OpNot || (u.Op == OpMinus && strings.HasPrefix(expr, "-")), " ") + expr
}

func (i *InExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) +
		strOpt(i.Not, " NOT") +
		" IN " + i.Right.SQL()
}

func (u *UnnestInCondition) SQL() string {
	return "UNNEST(" + u.Expr.SQL() + ")"
}

func (s *SubQueryInCondition) SQL() string {
	return "(" + s.Query.SQL() + ")"
}

func (v *ValuesInCondition) SQL() string {
	return "(" + sqlJoin(v.Exprs, ", ") + ")"
}

func (i *IsNullExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) +
		" IS " + strOpt(i.Not, "NOT ") + "NULL"
}

func (i *IsBoolExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + formatBoolUpper(i.Right)
}

func (i *IsUnknownExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + "UNKNOWN"
}

func (i *IsDistinctFromExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + "DISTINCT FROM " + paren(p, i.Right)
}

func (i *IsSourceExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + "SOURCE" + strOpt(!i.Of.Invalid(), " OF") + " " + paren(p, i.Right)
}

func (i *IsDestinationExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + "DESTINATION" + strOpt(!i.Of.Invalid(), " OF") + " " + paren(p, i.Right)
}

func (i *IsLabeledExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Left) + " IS " + strOpt(i.Not, "NOT ") + "LABELED " + i.Label.SQL()
}

func (b *BetweenExpr) SQL() string {
	p := exprPrec(b)
	return paren(p, b.Left) +
		strOpt(b.Not, " NOT") +
		" BETWEEN " + paren(p, b.RightStart) + " AND " + paren(p, b.RightEnd)
}

// sepBeforeDot returns a separator to be inserted between e and a following ".".
// Without it, a decimal integer literal and the "." would be lexed together as
// a float literal (e.g. `0 .A` would be printed as `0.A`).
func sepBeforeDot(e Expr) string {
	if lit, ok := e.(*IntLiteral); ok && lit.Base == 10 {
		return " "
	}
	return ""
}

func (s *SelectorExpr) SQL() string {
	p := exprPrec(s)
	return paren(p, s.Expr) + sepBeforeDot(s.Expr) + "." + s.Ident.SQL()
}

func (i *IndexExpr) SQL() string {
	p := exprPrec(i)
	return paren(p, i.Expr) + "[" + i.Index.SQL() + "]"
}

func (s *SubscriptSpecifierKeyword) SQL() string {
	return string(s.Keyword) + "(" + s.Expr.SQL() + ")"
}

func (c *CallExpr) SQL() string {
	return c.Func.SQL() + "(" + strOpt(c.Distinct, "DISTINCT ") +
		sqlJoin(c.Args, ", ") +
		strOpt(len(c.Args) > 0 && len(c.NamedArgs) > 0, ", ") +
		sqlJoin(c.NamedArgs, ", ") +
		sqlOpt(" ", c.NullHandling, "") +
		sqlOpt(" ", c.Having, "") +
		sqlOpt(" ", c.OrderBy, "") +
		sqlOpt(" ", c.Limit, "") +
		")" +
		sqlOpt(" ", c.Hint, "")
}

func (l *LambdaArg) SQL() string {
	// This implementation is not exactly matched with the doc comment for simplicity.
	return strOpt(!l.Lparen.Invalid(), "(") +
		sqlJoin(l.Args, ", ") +
		strOpt(!l.Lparen.Invalid(), ")") +
		" -> " +
		l.Expr.SQL()
}

func (c *TVFCallExpr) SQL() string {
	return c.Name.SQL() + "(" +
		sqlJoin(c.Args, ", ") +
		strOpt(len(c.Args) > 0 && len(c.NamedArgs) > 0, ", ") +
		sqlJoin(c.NamedArgs, ", ") +
		")" +
		sqlOpt(" ", c.Hint, "") +
		sqlOpt(" ", c.As, "") +
		sqlOpt(" ", c.Sample, "")
}

func (n *NamedArg) SQL() string { return n.Name.SQL() + " => " + n.Value.SQL() }

func (i *IgnoreNulls) SQL() string { return "IGNORE NULLS" }

func (r *RespectNulls) SQL() string { return "RESPECT NULLS" }

func (h *HavingMax) SQL() string { return "HAVING MAX " + h.Expr.SQL() }

func (h *HavingMin) SQL() string { return "HAVING MIN " + h.Expr.SQL() }

func (s *ExprArg) SQL() string {
	return s.Expr.SQL()
}

func (s *SequenceArg) SQL() string {
	return "SEQUENCE " + s.Expr.SQL()
}

func (s *ModelArg) SQL() string {
	return "MODEL " + s.Name.SQL()
}

func (s *TableArg) SQL() string {
	return "TABLE " + s.Name.SQL()
}

func (*CountStarExpr) SQL() string {
	return "COUNT(*)"
}

func (e *ExtractExpr) SQL() string {
	return "EXTRACT(" + e.Part.SQL() + " FROM " + e.Expr.SQL() +
		sqlOpt(" ", e.AtTimeZone, "") + ")"
}

func (a *AtTimeZone) SQL() string {
	return "AT TIME ZONE " + a.Expr.SQL()
}

func (r *ReplaceFieldsArg) SQL() string { return r.Expr.SQL() + " AS " + r.Field.SQL() }

func (r *ReplaceFieldsExpr) SQL() string {
	return "REPLACE_FIELDS(" + r.Expr.SQL() + ", " + sqlJoin(r.Fields, ", ") + ")"
}

func (n *WithExprVar) SQL() string { return n.Name.SQL() + " AS " + n.Expr.SQL() }

func (w *WithExpr) SQL() string {
	return "WITH(" + sqlJoin(w.Vars, ", ") + ", " + w.Expr.SQL() + ")"
}

func (c *CastExpr) SQL() string {
	return strOpt(c.Safe, "SAFE_") + "CAST(" + c.Expr.SQL() + " AS " + c.Type.SQL() + ")"
}

func (c *CaseExpr) SQL() string {
	return "CASE " + sqlOpt("", c.Expr, " ") +
		sqlJoin(c.Whens, " ") + " " +
		sqlOpt("", c.Else, " ") +
		"END"
}

func (c *CaseWhen) SQL() string {
	return "WHEN " + c.Cond.SQL() + " THEN " + c.Then.SQL()
}

func (c *CaseElse) SQL() string {
	return "ELSE " + c.Expr.SQL()
}

func (i *IfExpr) SQL() string {
	return "IF(" + i.Expr.SQL() + ", " + i.TrueResult.SQL() + ", " + i.ElseResult.SQL() + ")"
}

func (p *ParenExpr) SQL() string {
	return "(" + p.Expr.SQL() + ")"
}

func (s *ScalarSubQuery) SQL() string {
	return "(" + s.Query.SQL() + ")"
}

func (a *ArraySubQuery) SQL() string {
	return "ARRAY(" + a.Query.SQL() + ")"
}

func (e *ExistsSubQuery) SQL() string {
	return "EXISTS" +
		sqlOpt(" ", e.Hint, " ") +
		"(" + e.Query.SQL() + ")"
}

func (e *ExistsGQLSubQuery) SQL() string {
	return "EXISTS" + sqlOpt(" ", e.Hint, "") + " { " + sqlOpt("", e.GraphClause, " ") + e.Query.SQL() + " }"
}

func (a *ArrayGQLSubQuery) SQL() string {
	return "ARRAY { " + sqlOpt("", a.GraphClause, " ") + a.Query.SQL() + " }"
}

func (v *ValueGQLSubQuery) SQL() string {
	return "VALUE" + sqlOpt(" ", v.Hint, "") + " { " + sqlOpt("", v.GraphClause, " ") + v.Query.SQL() + " }"
}

func (g *GQLSubQueryInCondition) SQL() string {
	return "{ " + sqlOpt("", g.GraphClause, " ") + g.Query.SQL() + " }"
}

func (p *Param) SQL() string {
	return "@" + p.Name
}

func (i *Ident) SQL() string {
	return token.QuoteSQLIdent(i.Name)
}

// sqlQuoteIf quotes a bare identifier whose spelling collides in the caller's grammar.
func (i *Ident) sqlQuoteIf(names ...string) string {
	sql := i.SQL()
	if sql != i.Name {
		return sql
	}
	for _, name := range names {
		if char.EqualFold(i.Name, name) {
			return "`" + sql + "`"
		}
	}
	return sql
}

func (p *Path) SQL() string {
	return sqlJoin(p.Idents, ".")
}

func (a *ArrayLiteral) SQL() string {
	return strOpt(!a.Array.Invalid(), "ARRAY") +
		sqlOpt("<", a.Type, ">") +
		"[" + sqlJoin(a.Values, ", ") + "]"
}

func (s *TupleStructLiteral) SQL() string {
	return "(" + sqlJoin(s.Values, ", ") + ")"
}

func (s *TypedStructLiteral) SQL() string {
	return "STRUCT<" + sqlJoin(s.Fields, ", ") + ">(" + sqlJoin(s.Values, ", ") + ")"
}

func (s *TypelessStructLiteral) SQL() string {
	return strOpt(!s.Struct.Invalid(), "STRUCT") + "(" + sqlJoin(s.Values, ", ") + ")"
}

func (*NullLiteral) SQL() string {
	return "NULL"
}

func (b *BoolLiteral) SQL() string {
	return formatBoolUpper(b.Value)
}

func (i *IntLiteral) SQL() string {
	return i.Value
}

func (f *FloatLiteral) SQL() string {
	return f.Value
}

func (s *StringLiteral) SQL() string {
	return token.QuoteSQLString(s.Value)
}

func (b *BytesLiteral) SQL() string {
	return token.QuoteSQLBytes(b.Value)
}

func (d *DateLiteral) SQL() string {
	return "DATE " + d.Value.SQL()
}

func (t *TimestampLiteral) SQL() string {
	return "TIMESTAMP " + t.Value.SQL()
}

func (t *NumericLiteral) SQL() string {
	return "NUMERIC " + t.Value.SQL()
}

func (t *JSONLiteral) SQL() string {
	return "JSON " + t.Value.SQL()
}

func (n *IntervalLiteralSingle) SQL() string {
	return "INTERVAL " + n.Value.SQL() + " " + string(n.DateTimePart)
}

func (n *IntervalLiteralRange) SQL() string {
	return "INTERVAL " + n.Value.SQL() + " " + string(n.StartingDateTimePart) + " TO " + string(n.EndingDateTimePart)
}

// ================================================================================
//
// NEW constructors
//
// ================================================================================

func (n *NewConstructor) SQL() string {
	return "NEW " + n.Type.SQL() + "(" + sqlJoin(n.Args, ", ") + ")"
}

func (b *BracedNewConstructor) SQL() string {
	return "NEW " + b.Type.SQL() + " " + b.Body.SQL()
}

func (b *BracedConstructor) SQL() string {
	return "{" + sqlJoin(b.Fields, ", ") + "}"
}

func (b *BracedConstructorField) SQL() string {
	if _, ok := b.Value.(*BracedConstructor); ok {
		// Name {...}
		return b.Name.SQL() + " " + b.Value.SQL()
	}
	// Name: value
	return b.Name.SQL() + b.Value.SQL()
}

func (b *BracedConstructorFieldValueExpr) SQL() string { return ": " + b.Expr.SQL() }

// ================================================================================
//
// Type
//
// ================================================================================

func (s *SimpleType) SQL() string {
	return string(s.Name)
}

func (a *ArrayType) SQL() string {
	return "ARRAY<" + a.Item.SQL() + ">"
}

func (s *StructType) SQL() string {
	return "STRUCT<" + sqlJoin(s.Fields, ", ") + ">"
}

func (f *StructField) SQL() string {
	return sqlOpt("", f.Ident, " ") + f.Type.SQL()
}

func (n *NamedType) SQL() string {
	return sqlJoin(n.Path, ".")
}

// ================================================================================
//
// Cast for Special Cases
//
// ================================================================================

func (c *CastIntValue) SQL() string {
	return "CAST(" + c.Expr.SQL() + " AS INT64)"
}

func (c *CastNumValue) SQL() string {
	return "CAST(" + c.Expr.SQL() + " AS " + string(c.Type) + ")"
}

// ================================================================================
//
// DDL
//
// ================================================================================

func (g *Options) SQL() string { return "OPTIONS (" + sqlJoin(g.Records, ", ") + ")" }

func (g *OptionsDef) SQL() string {
	// Lowercase "null", "true", "false" is popular in option values.
	var valueSql string
	switch v := g.Value.(type) {
	case *NullLiteral:
		valueSql = "null"
	case *BoolLiteral:
		valueSql = strconv.FormatBool(v.Value)
	default:
		valueSql = g.Value.SQL()
	}
	return g.Name.SQL() + " = " + valueSql
}

func (c *CreateDatabase) SQL() string {
	return "CREATE DATABASE " + c.Name.SQL()
}

func (c *CreateLocalityGroup) SQL() string {
	return "CREATE LOCALITY GROUP " + c.Name.SQL() + sqlOpt(" ", c.Options, "")
}

func (a *AlterLocalityGroup) SQL() string {
	return "ALTER LOCALITY GROUP " + a.Name.SQL() + " SET " + a.Options.SQL()
}

func (d *DropLocalityGroup) SQL() string {
	return "DROP LOCALITY GROUP " + d.Name.SQL()
}

func (s *CreateSchema) SQL() string {
	return "CREATE" + strOpt(s.OrReplace, " OR REPLACE") + " SCHEMA " + strOpt(s.IfNotExists, "IF NOT EXISTS ") + s.Name.SQL()
}

func (s *DropSchema) SQL() string {
	return "DROP SCHEMA " + strOpt(s.IfExists, "IF EXISTS ") + s.Name.SQL()
}

func (d *AlterDatabase) SQL() string {
	return "ALTER DATABASE " + d.Name.SQL() + " SET " + d.Options.SQL()
}

func (c *CreatePlacement) SQL() string {
	return "CREATE PLACEMENT " + c.Name.SQL() + sqlOpt(" ", c.Options, " ")
}

func (d *DropPlacement) SQL() string { return "DROP PLACEMENT " + d.Name.SQL() }

func (p *ProtoBundleTypes) SQL() string { return "(" + sqlJoin(p.Types, ", ") + ")" }

func (b *CreateProtoBundle) SQL() string { return "CREATE PROTO BUNDLE " + b.Types.SQL() }

func (a *AlterProtoBundle) SQL() string {
	return "ALTER PROTO BUNDLE" +
		sqlOpt(" ", a.Insert, "") +
		sqlOpt(" ", a.Update, "") +
		sqlOpt(" ", a.Delete, "")
}

func (a *AlterProtoBundleInsert) SQL() string { return "INSERT " + a.Types.SQL() }

func (a *AlterProtoBundleUpdate) SQL() string { return "UPDATE " + a.Types.SQL() }

func (a *AlterProtoBundleDelete) SQL() string { return "DELETE " + a.Types.SQL() }

func (d *DropProtoBundle) SQL() string { return "DROP PROTO BUNDLE" }

func (c *CreateTable) SQL() string {
	return "CREATE TABLE " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() + " (\n" +
		indent + sqlJoin(c.Columns, ",\n"+indent) + strOpt(len(c.Columns) > 0 && (len(c.TableConstraints) > 0 || len(c.Synonyms) > 0), ",\n") +
		strOpt(len(c.TableConstraints) > 0, indent) + sqlJoin(c.TableConstraints, ",\n"+indent) + strOpt(len(c.TableConstraints) > 0 && len(c.Synonyms) > 0, ",\n") +
		strOpt(len(c.Synonyms) > 0, indent) + sqlJoin(c.Synonyms, ",\n") +
		"\n)" +
		strOpt(c.PrimaryKeys != nil, " PRIMARY KEY ("+sqlJoin(c.PrimaryKeys, ", ")+")") +
		sqlOpt("", c.Cluster, "") +
		sqlOpt("", c.RowDeletionPolicy, "") +
		sqlOpt(", ", c.Options, "")
}

func (c *CreateQueue) SQL() string {
	return "CREATE QUEUE " + strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() + " (\n" + indent + sqlJoin(c.Columns, ",\n"+indent) +
		"\n) PRIMARY KEY (" + sqlJoin(c.PrimaryKeys, ", ") + ")" +
		sqlOpt("", c.Cluster, "") + sqlOpt("", c.RowDeletionPolicy, "") +
		sqlOpt(", ", c.Options, "")
}

func (a *AlterQueue) SQL() string {
	return "ALTER QUEUE " + a.Name.SQL() + " " + a.QueueAlteration.SQL()
}

func (d *DropQueue) SQL() string {
	return "DROP QUEUE " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (q *QueueSetOptions) SQL() string { return "SET " + q.Options.SQL() }

func (s *Synonym) SQL() string { return "SYNONYM (" + s.Name.SQL() + ")" }

func (c *CreateSequence) SQL() string {
	return "CREATE SEQUENCE " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() +
		strOpt(len(c.Params) > 0, " "+sqlJoin(c.Params, " ")) +
		sqlOpt(" ", c.Options, "")
}

func (s *SkipRange) SQL() string {
	return "SKIP RANGE " + s.Min.SQL() + ", " + s.Max.SQL()
}

func (s *StartCounterWith) SQL() string {
	return "START COUNTER WITH " + s.Counter.SQL()
}

func (s *BitReversedPositive) SQL() string {
	return "BIT_REVERSED_POSITIVE"
}

func (c *AlterSequence) SQL() string {
	return "ALTER SEQUENCE " + c.Name.SQL() +
		sqlOpt(" SET ", c.Options, "") +
		sqlOpt(" ", c.RestartCounterWith, "") +
		sqlOpt(" ", c.SkipRange, "") +
		sqlOpt(" ", c.NoSkipRange, "")
}

func (c *CreateView) SQL() string {
	return "CREATE" + strOpt(c.OrReplace, " OR REPLACE") + " VIEW " + c.Name.SQL() +
		" SQL SECURITY " + string(c.SecurityType) + " AS " + c.Query.SQL()
}

func (d *DropView) SQL() string {
	return "DROP VIEW " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (c *ColumnDef) SQL() string {
	return c.Name.SQL() + " " + columnTypeSQL(c.Type) +
		strOpt(c.NotNull, " NOT NULL") +
		sqlOpt(" ", c.DefaultSemantics, "") +
		sqlOpt(" ", c.PlacementKey, "") +
		strOpt(!c.Hidden.Invalid(), " HIDDEN") +
		strOpt(c.PrimaryKey, " PRIMARY KEY") +
		sqlOpt(" ", c.Options, "")
}

func (*PlacementKey) SQL() string { return "PLACEMENT KEY" }

func (c *TableConstraint) SQL() string {
	return sqlOpt("CONSTRAINT ", c.Name, " ") + c.Constraint.SQL()
}

func (p *TablePrimaryKey) SQL() string {
	return "PRIMARY KEY (" + sqlJoin(p.Columns, ", ") + ")"
}

func (f *ForeignKey) SQL() string {
	return "FOREIGN KEY (" + sqlJoin(f.Columns, ", ") + ") " +
		"REFERENCES " + f.ReferenceTable.SQL() + " (" +
		sqlJoin(f.ReferenceColumns, ", ") + ")" +
		strOpt(f.OnDelete != "", " "+string(f.OnDelete)) +
		strOpt(f.Enforcement != "", " "+string(f.Enforcement))
}

func (c *Check) SQL() string {
	return "CHECK (" + c.Expr.SQL() + ")"
}

func (c *ColumnDefaultExpr) SQL() string {
	return "DEFAULT (" + c.Expr.SQL() + ")" + sqlOpt(" ", c.OnUpdate, "")
}

func (o *OnUpdate) SQL() string {
	return "ON UPDATE (" + o.Expr.SQL() + ")"
}

func (g *GeneratedColumnExpr) SQL() string {
	return "AS (" + g.Expr.SQL() + ")" + strOpt(!g.Stored.Invalid(), " STORED")
}

func (i *IdentityColumn) SQL() string {
	return "GENERATED BY DEFAULT AS IDENTITY" + strOpt(len(i.Params) > 0, " ("+sqlJoin(i.Params, " ")+")")
}

func (a *AutoIncrement) SQL() string {
	return "AUTO_INCREMENT"
}

func (i *IndexKey) SQL() string {
	return sqlOpt("", i.Name, "") + sqlOpt("(", i.Expr, ")") + strOpt(i.Dir != "", " "+string(i.Dir))
}

func (c *Cluster) SQL() string {
	return ",\n" + indent + "INTERLEAVE IN " + strOpt(c.Enforced, "PARENT ") + c.TableName.SQL() +
		strOpt(c.OnDelete != "", " "+string(c.OnDelete))
}

func (c *CreateRowDeletionPolicy) SQL() string {
	return ", " + c.RowDeletionPolicy.SQL()
}

func (r *RowDeletionPolicy) SQL() string {
	return "ROW DELETION POLICY ( OLDER_THAN ( " + r.ColumnName.SQL() + ", INTERVAL " + r.NumDays.SQL() + " DAY ))"
}

func (a *AlterTable) SQL() string {
	return "ALTER TABLE " + strOpt(a.IfExists, "IF EXISTS ") + a.Name.SQL() + " " + a.TableAlteration.SQL()
}

func (s *AddSynonym) SQL() string { return "ADD SYNONYM " + s.Name.SQL() }

func (s *DropSynonym) SQL() string { return "DROP SYNONYM " + s.Name.SQL() }

func (t *RenameTo) SQL() string { return "RENAME TO " + t.Name.SQL() + sqlOpt(", ", t.AddSynonym, "") }

func (a *AddColumn) SQL() string {
	return "ADD COLUMN " + strOpt(a.IfNotExists, "IF NOT EXISTS ") + a.Column.SQL()
}

func (a *AddTableConstraint) SQL() string {
	return "ADD " + a.TableConstraint.SQL()
}

func (a *AddRowDeletionPolicy) SQL() string {
	return "ADD " + a.RowDeletionPolicy.SQL()
}

func (d *DropColumn) SQL() string {
	return "DROP COLUMN " + d.Name.SQL()
}

func (d *DropConstraint) SQL() string {
	return "DROP CONSTRAINT " + d.Name.SQL()
}

func (d *DropRowDeletionPolicy) SQL() string {
	return "DROP ROW DELETION POLICY"
}

func (r *ReplaceRowDeletionPolicy) SQL() string {
	return "REPLACE " + r.RowDeletionPolicy.SQL()
}

func (s *SetOnDelete) SQL() string {
	return "SET " + string(s.OnDelete)
}

func (s *SetInterleaveIn) SQL() string {
	return "SET INTERLEAVE IN " + strOpt(s.Enforced, "PARENT ") + s.TableName.SQL() +
		strOpt(s.OnDelete != "", " "+string(s.OnDelete))
}

func (a *AlterTableSetOptions) SQL() string { return "SET " + a.Options.SQL() }

func (a *AlterColumn) SQL() string {
	return "ALTER COLUMN " + a.Name.SQL() + " " + a.Alteration.SQL()
}

func (a *AlterColumnType) SQL() string {
	return columnTypeSQL(a.Type) +
		strOpt(a.NotNull, " NOT NULL") +
		sqlOpt(" ", a.DefaultExpr, "") +
		sqlOpt(" ", a.GeneratedExpr, "")
}

func (a *AlterColumnSetOptions) SQL() string { return "SET " + a.Options.SQL() }

func (a *AlterColumnSetDefault) SQL() string { return "SET " + a.DefaultExpr.SQL() }

func (a *AlterColumnDropDefault) SQL() string { return "DROP DEFAULT" }

func (a *AlterColumnSetOnUpdate) SQL() string { return "SET " + a.OnUpdate.SQL() }

func (a *AlterColumnDropOnUpdate) SQL() string { return "DROP ON UPDATE" }

func (a *AlterColumnAlterIdentity) SQL() string { return "ALTER IDENTITY " + a.Alteration.SQL() }

func (r *RestartCounterWith) SQL() string { return "RESTART COUNTER WITH " + r.Counter.SQL() }

func (s *SetSkipRange) SQL() string { return "SET " + s.SkipRange.SQL() }

func (s *NoSkipRange) SQL() string { return "NO SKIP RANGE" }

func (s *SetNoSkipRange) SQL() string { return "SET NO SKIP RANGE" }

func (d *DropTable) SQL() string {
	return "DROP TABLE " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (r *RenameTable) SQL() string { return "RENAME TABLE " + sqlJoin(r.Tos, ", ") }

func (r *RenameTableTo) SQL() string { return r.Old.SQL() + " TO " + r.New.SQL() }

func (c *CreateIndex) SQL() string {
	return "CREATE " +
		strOpt(c.Unique, "UNIQUE ") +
		strOpt(c.NullFiltered, "NULL_FILTERED ") +
		"INDEX " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() + " ON " + c.TableName.SQL() + "(" +
		sqlJoin(c.Keys, ", ") +
		")" +
		sqlOpt(" ", c.Storing, "") +
		sqlOpt(" ", c.Where, "") +
		sqlOpt("", c.InterleaveIn, "") +
		sqlOpt(" ", c.Options, "")
}

func (c *CreateVectorIndex) SQL() string {
	return "CREATE VECTOR INDEX " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() + " ON " + c.TableName.SQL() + " (" + c.ColumnName.SQL() +
		strOpt(len(c.ExtraKeyColumns) > 0, ", "+sqlJoin(c.ExtraKeyColumns, ", ")) + ") " +
		sqlOpt("", c.Storing, " ") +
		sqlOpt("", c.Where, " ") +
		c.Options.SQL()
}

func (a *AlterVectorIndex) SQL() string {
	return "ALTER VECTOR INDEX " + a.Name.SQL() + " " + a.Alteration.SQL()
}

func (a *VectorIndexSetOptions) SQL() string { return "SET " + a.Options.SQL() }

func (v *VectorIndexRebuild) SQL() string { return "REBUILD" }

func (c *CreateChangeStream) SQL() string {
	return "CREATE CHANGE STREAM " + strOpt(c.IfNotExists, "IF NOT EXISTS ") + c.Name.SQL() +
		sqlOpt(" ", c.For, "") +
		sqlOpt(" ", c.Options, "")
}

func (c *ChangeStreamForAll) SQL() string {
	return "FOR ALL"
}

func (c *ChangeStreamForTables) SQL() string {
	return "FOR " + sqlJoin(c.Tables, ", ")
}

func (a *AlterChangeStream) SQL() string {
	return "ALTER CHANGE STREAM " + a.Name.SQL() + " " + a.ChangeStreamAlteration.SQL()
}

func (a ChangeStreamSetFor) SQL() string {
	return "SET " + a.For.SQL()
}

func (a ChangeStreamDropForAll) SQL() string {
	return "DROP FOR ALL"
}

func (a ChangeStreamSetOptions) SQL() string {
	return "SET " + a.Options.SQL()
}

func (c *ChangeStreamForTable) SQL() string {
	return c.TableName.SQL() + strOpt(!c.Rparen.Invalid(), "("+sqlJoin(c.Columns, ", ")+")")
}

func (d *DropChangeStream) SQL() string {
	return "DROP CHANGE STREAM " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (s *Storing) SQL() string {
	return "STORING (" + sqlJoin(s.Columns, ", ") + ")"
}

func (i *InterleaveIn) SQL() string {
	return ", INTERLEAVE IN " + i.TableName.SQL()
}

func (a *AlterIndex) SQL() string {
	return "ALTER INDEX " + a.Name.SQL() + " " + a.IndexAlteration.SQL()
}

func (a *AddStoredColumn) SQL() string {
	return "ADD STORED COLUMN " + a.Name.SQL()
}

func (a *DropStoredColumn) SQL() string {
	return "DROP STORED COLUMN " + a.Name.SQL()
}

func (d *DropIndex) SQL() string {
	return "DROP INDEX " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (d *DropVectorIndex) SQL() string {
	return "DROP VECTOR INDEX " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (d *DropSequence) SQL() string {
	return "DROP SEQUENCE " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (c *CreateRole) SQL() string {
	return "CREATE ROLE " + c.Name.SQL()
}

func (d *DropRole) SQL() string {
	return "DROP ROLE " + d.Name.SQL()
}

func (g *Grant) SQL() string {
	return "GRANT " + g.Privilege.SQL() + " TO ROLE " + sqlJoin(g.Roles, ", ")
}

func (r *Revoke) SQL() string {
	return "REVOKE " + r.Privilege.SQL() + " FROM ROLE " + sqlJoin(r.Roles, ", ")
}

func (p *PrivilegeOnQueue) SQL() string {
	return sqlJoin(p.Privileges, ", ") + " ON QUEUE " + sqlJoin(p.Names, ", ")
}

func (p *PrivilegeOnTable) SQL() string {
	return sqlJoin(p.Privileges, ", ") + " ON TABLE " + sqlJoin(p.Names, ", ")
}

func (p *PrivilegeOnAllTablesInSchema) SQL() string {
	return sqlJoin(p.Privileges, ", ") + " ON ALL TABLES IN SCHEMA " + sqlJoin(p.Schemas, ", ")
}

func (p *PrivilegeOnSequence) SQL() string {
	return sqlJoin(p.Privileges, ", ") + " ON SEQUENCE " + sqlJoin(p.Names, ", ")
}

func (p *PrivilegeOnAllSequencesInSchema) SQL() string {
	return sqlJoin(p.Privileges, ", ") + " ON ALL SEQUENCES IN SCHEMA " + sqlJoin(p.Schemas, ", ")
}

func (s *SelectPrivilege) SQL() string {
	return "SELECT" +
		strOpt(len(s.Columns) > 0, "("+sqlJoin(s.Columns, ", ")+")")
}

func (i *InsertPrivilege) SQL() string {
	return "INSERT" +
		strOpt(len(i.Columns) > 0, "("+sqlJoin(i.Columns, ", ")+")")
}

func (u *UpdatePrivilege) SQL() string {
	return "UPDATE" +
		strOpt(len(u.Columns) > 0, "("+sqlJoin(u.Columns, ", ")+")")
}

func (d *DeletePrivilege) SQL() string {
	return "DELETE"
}

func (p *SelectPrivilegeOnChangeStream) SQL() string {
	return "SELECT ON CHANGE STREAM " + sqlJoin(p.Names, ", ")
}

func (p *SelectPrivilegeOnAllChangeStreamsInSchema) SQL() string {
	return "SELECT ON ALL CHANGE STREAMS IN SCHEMA " + sqlJoin(p.Schemas, ", ")
}

func (s *SelectPrivilegeOnView) SQL() string {
	return "SELECT ON VIEW " + sqlJoin(s.Names, ", ")
}

func (s *SelectPrivilegeOnAllViewsInSchema) SQL() string {
	return "SELECT ON ALL VIEWS IN SCHEMA " + sqlJoin(s.Schemas, ", ")
}

func (e *ExecutePrivilegeOnTableFunction) SQL() string {
	return "EXECUTE ON TABLE FUNCTION " + sqlJoin(e.Names, ", ")
}

func (u *UsagePrivilegeOnSchema) SQL() string {
	if !u.Default.Invalid() {
		return "USAGE ON SCHEMA DEFAULT"
	}
	return "USAGE ON SCHEMA " + sqlJoin(u.Schemas, ", ")
}

func (r *RolePrivilege) SQL() string {
	return "ROLE " + sqlJoin(r.Names, ", ")
}

func (s *AlterStatistics) SQL() string {
	return "ALTER STATISTICS " + s.Name.SQL() + " SET " + s.Options.SQL()
}
func (a *Analyze) SQL() string { return "ANALYZE" }

func (p *FunctionParam) SQL() string {
	return p.Name.SQL() + " " + p.Type.SQL() + sqlOpt(" DEFAULT ", p.DefaultExpr, "")
}

func (c *CreateFunction) SQL() string {
	return "CREATE" +
		strOpt(c.OrReplace, " OR REPLACE") +
		" FUNCTION " +
		c.Name.SQL() +
		" (" + sqlJoin(c.Params, ", ") + ")" +
		sqlOpt(" RETURNS ", c.ReturnType, "") +
		strOpt(c.Determinism != "", " "+string(c.Determinism)) +
		strOpt(c.Language != "", " LANGUAGE "+c.Language) +
		strOpt(c.Remote, " REMOTE") +
		strOpt(c.SqlSecurity != "", " SQL SECURITY "+string(c.SqlSecurity)) +
		sqlOpt(" ", c.Options, "") +
		sqlOpt(" AS (", c.Definition, ")")
}

func (d *DropFunction) SQL() string {
	return "DROP" +
		" FUNCTION " +
		strOpt(d.IfExists, "IF EXISTS ") +
		d.Name.SQL()
}

func (c *CreateModelColumn) SQL() string {
	return c.Name.SQL() + " " + columnTypeSQL(c.DataType) + sqlOpt(" ", c.Options, "")
}

func (c *CreateModelInputOutput) SQL() string {
	return "INPUT (" + sqlJoin(c.InputColumns, ", ") + ") OUTPUT (" + sqlJoin(c.OutputColumns, ", ") + ")"
}

func (c *CreateModel) SQL() string {
	return "CREATE " + strOpt(c.OrReplace, "OR REPLACE ") +
		"MODEL " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() +
		sqlOpt(" ", c.InputOutput, "") +
		" REMOTE" +
		sqlOpt(" ", c.Options, "")
}

func (a *AlterModel) SQL() string {
	return "ALTER MODEL " +
		strOpt(a.IfExists, "IF EXISTS ") +
		a.Name.SQL() +
		" SET " + a.Options.SQL()
}

func (d *DropModel) SQL() string {
	return "DROP MODEL " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

// ================================================================================
//
// GQL schema statements
//
// ================================================================================

func (c *CreatePropertyGraph) SQL() string {
	return "CREATE " +
		strOpt(c.OrReplace, "OR REPLACE ") +
		"PROPERTY GRAPH " +
		strOpt(c.IfNotExists, "IF NOT EXISTS ") +
		c.Name.SQL() + " " + c.Content.SQL() + sqlOpt(" ", c.Options, "")
}

func (p *PropertyGraphContent) SQL() string {
	return p.NodeTables.SQL() + sqlOpt(" ", p.EdgeTables, "")
}

func (p *PropertyGraphNodeTables) SQL() string {
	return "NODE TABLES " + p.Tables.SQL()
}

func (p *PropertyGraphEdgeTables) SQL() string {
	return "EDGE TABLES " + p.Tables.SQL()
}

func (p *PropertyGraphElementList) SQL() string {
	return "(" + sqlJoin(p.Elements, ", ") + ")"
}

func (p *PropertyGraphElement) SQL() string {
	return p.Name.SQL() +
		sqlOpt(" AS ", p.Alias, "") +
		sqlOpt(" ", p.Keys, "") +
		sqlOpt(" ", p.Properties, "") +
		sqlOpt(" ", p.DynamicLabel, "") +
		sqlOpt(" ", p.DynamicProperties, "")
}

func (p *PropertyGraphSingleProperties) SQL() string { return p.Properties.SQL() }

func (p *PropertyGraphLabelAndPropertiesList) SQL() string {
	return sqlJoin(p.LabelAndProperties, " ")
}

func (p *PropertyGraphLabelAndProperties) SQL() string {
	return p.Label.SQL() + sqlOpt(" ", p.Properties, "")
}

func (p *PropertyGraphElementLabelLabelName) SQL() string { return "LABEL " + p.Name.SQL() }

func (p *PropertyGraphElementLabelDefaultLabel) SQL() string {
	return "DEFAULT LABEL" + sqlOpt(" ", p.Options, "")
}

func (p *PropertyGraphNodeElementKey) SQL() string { return p.Key.SQL() }

func (p *PropertyGraphEdgeElementKeys) SQL() string {
	return sqlOpt("", p.Element, " ") +
		p.Source.SQL() + " " + p.Destination.SQL()
}

func (p *PropertyGraphElementKey) SQL() string { return "KEY " + p.Keys.SQL() }

func (p *PropertyGraphSourceKey) SQL() string {
	return "SOURCE KEY " + p.Keys.SQL() +
		" REFERENCES " + p.ElementReference.SQL() +
		sqlOpt(" ", p.ReferenceColumns, "")
}

func (p *PropertyGraphDestinationKey) SQL() string {
	return "DESTINATION KEY " + p.Keys.SQL() +
		" REFERENCES " + p.ElementReference.SQL() +
		sqlOpt(" ", p.ReferenceColumns, "")
}

func (p *PropertyGraphColumnNameList) SQL() string {
	return "(" + sqlJoin(p.ColumnNameList, ", ") + ")"
}

func (p *PropertyGraphNoProperties) SQL() string {
	return "NO PROPERTIES"
}

func (p *PropertyGraphPropertiesAre) SQL() string {
	return "PROPERTIES ARE ALL COLUMNS" + sqlOpt(" EXCEPT ", p.ExceptColumns, "")
}

func (p *PropertyGraphDerivedPropertyList) SQL() string {
	return "PROPERTIES (" + sqlJoin(p.DerivedProperties, ", ") + ")"
}

func (p *PropertyGraphDerivedProperty) SQL() string {
	return p.Expr.SQL() + sqlOpt(" AS ", p.Alias, "") + sqlOpt(" ", p.Options, "")
}

func (p *PropertyGraphDynamicLabel) SQL() string {
	return "DYNAMIC LABEL (" + p.ColumnName.SQL() + ")"
}

func (p *PropertyGraphDynamicProperties) SQL() string {
	return "DYNAMIC PROPERTIES (" + p.ColumnName.SQL() + ")"
}

func (g *DropPropertyGraph) SQL() string {
	return "DROP PROPERTY GRAPH " +
		strOpt(g.IfExists, "IF EXISTS ") +
		g.Name.SQL()
}

// ================================================================================
//
// Types for Schema
//
// ================================================================================

func (s *ScalarSchemaType) SQL() string {
	return string(s.Name)
}

func (s *SizedSchemaType) SQL() string {
	return string(s.Name) +
		"(" + strIfElse(s.Max, "MAX", sqlOpt("", s.Size, "")) + ")"
}

func (a *ArraySchemaType) SQL() string {
	return a.sqlWithItem(a.Item.SQL())
}

func (a *ArraySchemaType) sqlWithItem(itemSQL string) string {
	return "ARRAY<" + itemSQL + ">" + strOpt(len(a.NamedArgs) > 0, "("+sqlJoin(a.NamedArgs, ", ")+")")
}

// Column DDL needs quotes where a built-in type name would otherwise be
// consumed instead of the named type. Leave casts and function types alone.
func columnTypeSQL(t SchemaType) string {
	switch t := t.(type) {
	case *NamedType:
		// The built-in UUID type is also a NamedType, so quote UUID only as a qualifier.
		if len(t.Path) == 1 && char.EqualFold(t.Path[0].Name, "UUID") {
			return t.SQL()
		}
		if len(t.Path) > 0 {
			head := t.Path[0].sqlQuoteIf(
				"BOOL", "BYTES", "DATE", "FLOAT32", "FLOAT64", "INT64", "JSON", "NUMERIC", "PG", "STRING", "TIMESTAMP", "TOKENLIST", "UUID",
			)
			return head + strOpt(len(t.Path) > 1, "."+sqlJoin(t.Path[1:], "."))
		}
	case *ArraySchemaType:
		return t.sqlWithItem(columnTypeSQL(t.Item))
	}
	return t.SQL()
}

// ================================================================================
//
// Search Index DDL
//
// ================================================================================

func (c *CreateSearchIndex) SQL() string {
	return "CREATE SEARCH INDEX " + c.Name.SQL() + " ON " + c.TableName.SQL() +
		"(" + sqlJoin(c.TokenListPart, ", ") + ")" +
		sqlOpt(" ", c.Storing, "") +
		strOpt(len(c.PartitionColumns) > 0, " PARTITION BY "+sqlJoin(c.PartitionColumns, ", ")) +
		sqlOpt(" ", c.OrderBy, "") +
		sqlOpt(" ", c.Where, "") +
		sqlOpt("", c.Interleave, "") +
		sqlOpt(" ", c.Options, "")
}

func (d *DropSearchIndex) SQL() string {
	return "DROP SEARCH INDEX " + strOpt(d.IfExists, "IF EXISTS ") + d.Name.SQL()
}

func (a *AlterSearchIndex) SQL() string {
	return "ALTER SEARCH INDEX " + a.Name.SQL() + " " + a.IndexAlteration.SQL()
}

// ================================================================================
//
// DML
//
// ================================================================================

func (w *WithAction) SQL() string {
	return "WITH ACTION" + sqlOpt(" ", w.Alias, "")
}

func (t *ThenReturn) SQL() string {
	return "THEN RETURN " + sqlOpt("", t.WithAction, " ") + sqlJoin(t.Items, ", ")
}

func (a *AssertRowsModified) SQL() string {
	return "ASSERT_ROWS_MODIFIED " + a.NumRows.SQL()
}

func (i *Insert) SQL() string {
	return sqlOpt("", i.Hint, " ") +
		"INSERT " +
		strOpt(!i.Or.Invalid(), "OR ") +
		strOpt(i.InsertOrType != "", string(i.InsertOrType)+" ") +
		"INTO " + i.TableName.SQL() +
		sqlOpt("", i.TableHint, "") +
		sqlOpt(" ", i.As, "") + " (" +
		sqlJoin(i.Columns, ", ") +
		") " +
		i.Input.SQL() +
		sqlOpt(" ", i.OnConflict, "") +
		sqlOpt(" ", i.AssertRowsModified, "") +
		sqlOpt(" ", i.ThenReturn, "")
}

func (v *ValuesInput) SQL() string {
	return "VALUES " + sqlJoin(v.Rows, ", ")
}

func (v *ValuesRow) SQL() string {
	return "(" + sqlJoin(v.Exprs, ", ") + ")"
}

func (d *DefaultExpr) SQL() string {
	if d.Default {
		return "DEFAULT"
	}
	return d.Expr.SQL()
}

func (s *SubQueryInput) SQL() string {
	return s.Query.SQL()
}

func (o *OnConflict) SQL() string {
	return "ON CONFLICT" +
		sqlOpt(" ", o.ConflictTarget, "") +
		" " + o.ConflictAction.SQL()
}

func (c *ConflictTargetColumns) SQL() string {
	return "(" + sqlJoin(c.Columns, ", ") + ")"
}

func (c *ConflictTargetOnConstraint) SQL() string {
	return "ON UNIQUE CONSTRAINT " + c.Name.SQL()
}

func (c *ConflictActionDoNothing) SQL() string {
	return "DO NOTHING"
}

func (c *ConflictActionDoUpdate) SQL() string {
	return "DO UPDATE SET " +
		sqlJoin(c.UpdateItems, ", ") +
		sqlOpt(" ", c.Where, "")
}

func (d *Delete) SQL() string {
	return sqlOpt("", d.Hint, " ") +
		"DELETE FROM " +
		d.TableName.SQL() +
		sqlOpt("", d.TableHint, "") + " " +
		sqlOpt("", d.As, " ") +
		d.Where.SQL() +
		sqlOpt(" ", d.AssertRowsModified, "") +
		sqlOpt(" ", d.ThenReturn, "")
}

func (u *Update) SQL() string {
	return sqlOpt("", u.Hint, " ") +
		"UPDATE " + u.TableName.SQL() +
		sqlOpt("", u.TableHint, "") + " " +
		sqlOpt("", u.As, " ") +
		"SET " +
		sqlJoin(u.Updates, ", ") +
		" " + u.Where.SQL() +
		sqlOpt(" ", u.ThenReturn, "")
}

func (u *UpdateItemSetValue) SQL() string {
	return sqlJoin(u.Path, ".") + " = " + u.DefaultExpr.SQL()
}

func (u *UpdateItemDML) SQL() string {
	return "(" + u.DML.SQL() + ")"
}

// ================================================================================
//
// Procedural language
//
// ================================================================================

func (c *Call) SQL() string {
	return "CALL " + c.Name.SQL() + "(" + sqlJoin(c.Args, ", ") + ")"
}

// ================================================================================
//
// GQL
//
// ================================================================================

func (n *GraphTableExpr) SQL() string {
	return "GRAPH_TABLE(" + n.GraphName.SQL() + " " + n.Query.SQL() + ")" + sqlOpt(" ", n.As, "") + sqlOpt(" ", n.Sample, "")
}

func (m *GraphTableMatch) SQL() string {
	return m.Match.SQL() + sqlOpt(" ", m.Columns, "")
}

func (c *GraphTableColumns) SQL() string {
	return "COLUMNS(" + sqlJoin(c.Items, ", ") + ")"
}

func (q *GQLGraphQuery) SQL() string {
	return sqlOpt("", q.Hint, " ") + q.GraphClause.SQL() + " " + q.Query.SQL()
}

func (c *GQLGraphClause) SQL() string {
	return "GRAPH " + c.PropertyGraphName.SQL()
}

func (s *GQLMultiLinearQueryStatement) SQL() string {
	return sqlJoin(s.Statements, " NEXT ")
}

func (s *GQLSimpleLinearQueryStatement) SQL() string {
	return sqlJoin(s.Statements, " ")
}

func (s *GQLCompoundLinearQueryStatement) SQL() string {
	sep := " " + string(s.Op) + strOpt(s.AllOrDistinct != "", " "+string(s.AllOrDistinct)) + " "
	return sqlJoin(s.Statements, sep)
}

func (n *GQLMatch) SQL() string {
	return strOpt(!n.Optional.Invalid(), "OPTIONAL ") + "MATCH" + sqlOpt(" ", n.Hint, "") + " " + n.Pattern.SQL()
}

func (s *GQLReturn) SQL() string {
	return "RETURN " + strOpt(s.AllOrDistinct != "", string(s.AllOrDistinct)+" ") + sqlJoin(s.Items, ", ") +
		sqlOpt(" ", s.GroupBy, "") + sqlOpt(" ", s.OrderBy, "") + sqlOpt(" ", s.Offset, "") + sqlOpt(" ", s.Limit, "")
}

func (i *GQLReturnItem) SQL() string {
	if !i.Star.Invalid() {
		return "*"
	}
	return i.Expr.SQL() + sqlOpt(" ", i.Alias, "")
}

func (s *GQLWith) SQL() string {
	return "WITH " + strOpt(s.AllOrDistinct != "", string(s.AllOrDistinct)+" ") + sqlJoin(s.Items, ", ") +
		sqlOpt(" ", s.GroupBy, "")
}

func (s *GQLFilter) SQL() string {
	return strOpt(!s.Filter.Invalid(), "FILTER ") + strOpt(!s.Where.Invalid(), "WHERE ") + s.Expr.SQL()
}

func (s *GQLFor) SQL() string {
	return "FOR " + s.Ident.SQL() + " IN " + s.Expr.SQL() + sqlOpt(" ", s.WithOffset, "")
}

func (s *GQLLet) SQL() string {
	return "LET " + sqlJoin(s.Items, ", ")
}

func (i *GQLLetItem) SQL() string {
	return i.Ident.SQL() + " = " + i.Expr.SQL()
}

func (s *GQLOrderBy) SQL() string {
	return "ORDER BY " + sqlJoin(s.Items, ", ")
}

func (i *GQLOrderByItem) SQL() string {
	return i.Expr.SQL() + sqlOpt(" ", i.Collate, "") + strOpt(i.Dir != "", " "+string(i.Dir))
}

func (s *GQLLimit) SQL() string {
	return "LIMIT " + s.Limit.SQL()
}

func (s *GQLOffset) SQL() string {
	return s.Keyword + " " + s.Offset.SQL()
}

// ================================================================================
//
// GQL patterns
//
// ================================================================================

func (n *GQLGraphPattern) SQL() string {
	return sqlJoin(n.Paths, ", ") + sqlOpt(" ", n.Where, "")
}

func (n *GQLTopLevelPathPattern) SQL() string {
	return sqlOpt("", n.Hint, " ") + sqlOpt("", n.Variable, " = ") + sqlOpt("", n.SearchPrefix, " ") + sqlOpt("", n.Mode, " ") + n.Path.SQL()
}

func (n *GQLPathSearchPrefix) SQL() string {
	if (n.Prefix == GQLSearchPrefixShortest || n.Prefix == GQLSearchPrefixCheapest) && n.Count == nil {
		panic(fmt.Sprintf("GQLPathSearchPrefix.SQL: %s requires Count", n.Prefix))
	}
	return string(n.Prefix) + sqlOpt(" ", n.Count, "")
}

func (n *GQLPathModeClause) SQL() string {
	return string(n.Mode) + strOpt(n.Suffix != "", " "+string(n.Suffix))
}

func (n *GQLPathPattern) SQL() string {
	return sqlJoin(n.Terms, "")
}

func (n *GQLPathTerm) SQL() string {
	return sqlOpt("", n.Hint, " ") + n.Primary.SQL() + sqlOpt("", n.Quantifier, "")
}

func (n *GQLSubpathPattern) SQL() string {
	return "(" + sqlOpt("", n.Hint, " ") + sqlOpt("", n.Mode, " ") + n.Path.SQL() + sqlOpt(" ", n.Where, "") + ")"
}

func (n *GQLNodePattern) SQL() string {
	return "(" + n.Pattern.SQL() + ")"
}

func (n *GQLEdgePattern) SQL() string {
	lArrow := strOpt(n.Direction == GQLEdgeDirectionLeft, "<")
	rArrow := strOpt(n.Direction == GQLEdgeDirectionRight, ">")

	return lArrow + strIfElse(n.Filler != nil, sqlOpt("-[", n.Filler, "]-"), "-") + rArrow
}

func (n *GQLElementPatternFiller) SQL() string {
	s := sqlOpt("", n.Hint, " ") + sqlOpt("", n.Variable, "")
	if n.Label != nil {
		// "IS label" needs a space after the variable; ":label" does not.
		if n.Variable != nil && n.Label.Colon.Invalid() {
			s += " "
		}
		s += n.Label.SQL()
	}
	return s + sqlOpt(" ", n.Properties, "") + sqlOpt(" ", n.Where, "") + sqlOpt(" COST ", n.Cost, "")
}

func (n *GQLLabelFilter) SQL() string {
	return strIfElse(n.Colon.Invalid(), "IS ", ":") + n.Expr.SQL()
}

func (n *GQLNameLabel) SQL() string {
	return n.Name.SQL()
}

func (n *GQLWildcardLabel) SQL() string {
	return "%"
}

func (n *GQLLabelBinaryExpr) SQL() string {
	p := gqlLabelPrec(n)
	return gqlLabelParen(p, n.Left) +
		" " + string(n.Op) + " " +
		gqlLabelParen(p, n.Right)
}

func (n *GQLLabelUnaryExpr) SQL() string {
	return string(n.Op) + gqlLabelParen(gqlLabelPrec(n), n.Expr)
}

func (n *GQLLabelParenExpr) SQL() string {
	return "(" + n.Expr.SQL() + ")"
}

func gqlLabelPrec(e GQLLabelExpression) prec {
	switch e := e.(type) {
	case *GQLNameLabel, *GQLWildcardLabel, *GQLLabelParenExpr:
		return precLit
	case *GQLLabelUnaryExpr:
		return precNot
	case *GQLLabelBinaryExpr:
		switch e.Op {
		case GQLLabelOpAnd:
			return precAnd
		case GQLLabelOpOr:
			return precOr
		}
	}

	panic(fmt.Sprintf("gqlLabelPrec: unhandled label expression: %T", e))
}

func gqlLabelParen(p prec, e GQLLabelExpression) string {
	if gqlLabelPrec(e) <= p {
		return e.SQL()
	}
	return "(" + e.SQL() + ")"
}

func (n *GQLProperties) SQL() string {
	return "{" + sqlJoin(n.Fields, ", ") + "}"
}

func (n *GQLPropertyField) SQL() string {
	return n.Name.SQL() + ": " + n.Value.SQL()
}

func (n *GQLSymbolQuantifier) SQL() string {
	return string(n.Op)
}

func (n *GQLFixedQuantifier) SQL() string {
	return "{" + n.Count.SQL() + "}"
}

func (n *GQLBoundedQuantifier) SQL() string {
	return "{" + sqlOpt("", n.Low, "") + "," + sqlOpt("", n.High, "") + "}"
}
