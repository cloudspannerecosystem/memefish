package memefish

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cloudspannerecosystem/memefish/ast"
	"github.com/cloudspannerecosystem/memefish/char"
	"github.com/cloudspannerecosystem/memefish/token"
)

type Parser struct {
	*Lexer

	errors []*Error
}

// ParseStatement parses a SQL statement.
func (p *Parser) ParseStatement() (stmt ast.Statement, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			stmt = &ast.BadStatement{BadNode: p.handleParseStatementError(r, l)}
		}
		err = p.collectError()
	}()

	p.nextToken()
	stmt = p.parseStatement()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return stmt, nil
}

// ParseStatements parses SQL statements list separated by semi-colon.
func (p *Parser) ParseStatements() (stmts []ast.Statement, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			stmts = append(stmts, &ast.BadStatement{BadNode: p.handleParseStatementError(r, l)})
		}
		err = p.collectError()
	}()

	p.nextToken()
	stmts = parseStatements(
		p,
		p.parseStatement,
		func(bad *ast.BadNode) ast.Statement { return &ast.BadStatement{BadNode: bad} },
	)
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return stmts, nil
}

// ParseQuery parses a query statement.
func (p *Parser) ParseQuery() (stmt *ast.QueryStatement, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			stmt = &ast.QueryStatement{Query: &ast.BadQueryExpr{BadNode: p.handleParseStatementError(r, l)}}
		}
		err = p.collectError()
	}()

	p.nextToken()
	stmt = p.parseQueryStatement()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return stmt, nil
}

func (p *Parser) ParseGQLQuery() (stmt *ast.GQLGraphQuery, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			p.handleParseStatementError(r, l)
		}
		err = p.collectError()
	}()

	p.nextToken()
	stmt = p.parseGQLQuery()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return stmt, nil
}

// ParseExpr parses a SQL expression.
func (p *Parser) ParseExpr() (expr ast.Expr, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			expr = p.handleParseExprError(r, l)
		}
		err = p.collectError()
	}()

	p.nextToken()
	expr = p.parseExpr()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return expr, nil
}

// ParseType parses a type name.
func (p *Parser) ParseType() (t ast.Type, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			t = p.handleParseTypeError(r, l)
		}
		err = p.collectError()
	}()

	p.nextToken()
	t = p.parseType()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return t, nil
}

// ParseSchemaType parses a schema type.
func (p *Parser) ParseSchemaType() (t ast.SchemaType, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			t = p.handleParseTypeError(r, l)
		}
		err = p.collectError()
	}()

	p.nextToken()
	t = p.parseSchemaType()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return t, nil
}

// ParseGQLGraphPattern parses a standalone GQL graph pattern.
//
// This is deliberate public API: a graph pattern is not otherwise reachable as
// a top-level entry point (it only appears inside a MATCH statement), so this
// method lets callers and the `tools/parse -mode gql_graph_pattern` harness
// parse and inspect graph patterns in isolation for testing and tooling.
// Malformed input returns a *ast.BadGQLGraphPattern together with the parse
// error; trailing tokens also make the whole fragment malformed. The returned
// node remains safe to inspect, walk, and unparse.
func (p *Parser) ParseGQLGraphPattern() (pattern ast.GQLGraphPatternNode, err error) {
	entry := p.cloneLexer()
	var patternStart *Lexer
	defer func() {
		if r := recover(); r != nil {
			if patternStart == nil {
				p.handleError(r, entry)
				if p.Token.Kind == "" {
					p.Lexer.nextToken(true)
				}
			} else {
				p.handleError(r, patternStart)
			}
			pattern = &ast.BadGQLGraphPattern{BadNode: p.consumeBadGQLGraphPattern()}
		}
		if len(p.errors) > 0 {
			if _, ok := pattern.(*ast.BadGQLGraphPattern); !ok {
				p.Lexer = patternStart
				pattern = &ast.BadGQLGraphPattern{BadNode: p.consumeBadGQLGraphPattern()}
			}
			err = MultiError(p.errors)
			p.errors = nil
		}
	}()

	p.nextToken()
	patternStart = p.cloneLexer()
	pattern = p.parseGQLGraphPattern()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return pattern, nil
}

// ParseDDL parses a CREATE/ALTER/DROP statement.
func (p *Parser) ParseDDL() (ddl ast.DDL, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			ddl = &ast.BadDDL{BadNode: p.handleParseStatementError(r, l)}
		}
		err = p.collectError()
	}()

	p.nextToken()
	ddl = p.parseDDL()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return ddl, nil
}

// ParseDDLs parses CREATE/ALTER/DROP statements list separated by semi-colon.
func (p *Parser) ParseDDLs() (ddls []ast.DDL, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			ddls = append(ddls, &ast.BadDDL{BadNode: p.handleParseStatementError(r, l)})
		}
		err = p.collectError()
	}()

	p.nextToken()
	ddls = parseStatements(
		p,
		p.parseDDL,
		func(bad *ast.BadNode) ast.DDL { return &ast.BadDDL{BadNode: bad} },
	)
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return ddls, nil
}

// ParseDML parses a INSERT/DELETE/UPDATE statement.
func (p *Parser) ParseDML() (dml ast.DML, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			dml = &ast.BadDML{BadNode: p.handleParseStatementError(r, l)}
		}
		err = p.collectError()
	}()

	p.nextToken()
	dml = p.parseDML()
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return dml, nil
}

// ParseDMLs parses INSERT/DELETE/UPDATE statements list separated by semi-colon.
func (p *Parser) ParseDMLs() (dmls []ast.DML, err error) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			dmls = append(dmls, &ast.BadDML{BadNode: p.handleParseStatementError(r, l)})
		}
		err = p.collectError()
	}()

	p.nextToken()
	dmls = parseStatements(
		p,
		p.parseDML,
		func(bad *ast.BadNode) ast.DML { return &ast.BadDML{BadNode: bad} },
	)
	if p.Token.Kind != token.TokenEOF {
		p.errors = append(p.errors, p.errorfAtToken(&p.Token, "expected token: <eof>, but: %s", p.Token.Kind))
	}

	return dmls, nil
}

func (p *Parser) parseStatement() (stmt ast.Statement) {
	l := p.cloneLexer()
	defer func() {
		// Panic on tryParseHint()
		if r := recover(); r != nil {
			stmt = &ast.BadStatement{BadNode: p.handleParseStatementError(r, l)}
		}
	}()

	hint := p.tryParseHint()
	return p.parseStatementInternal(hint)
}

func (p *Parser) parseStatementInternal(hint *ast.Hint) (stmt ast.Statement) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			stmt = &ast.BadStatement{
				Hint:    hint,
				BadNode: p.handleParseStatementError(r, l),
			}
		}
	}()

	switch {
	case p.Token.Kind == "SELECT" || p.Token.Kind == "WITH" || p.Token.Kind == "(" || p.Token.Kind == "FROM":
		return p.parseQueryStatementInternal(hint)
	case p.Token.IsKeywordLike("GRAPH"):
		return p.parseGQLQueryInternal(hint)
	case p.Token.IsKeywordLike("INSERT") || p.Token.IsKeywordLike("DELETE") || p.Token.IsKeywordLike("UPDATE"):
		return p.parseDMLInternal(hint, false)
	case hint != nil:
		panic(p.errorfAtPosition(hint.Pos(), p.Token.End, "statement hint is only permitted before query or DML, but got: %s", p.Token.Raw))
	case p.Token.Kind == "CREATE" || p.Token.IsKeywordLike("ALTER") || p.Token.IsKeywordLike("DROP") ||
		p.Token.IsKeywordLike("RENAME") || p.Token.IsKeywordLike("GRANT") || p.Token.IsKeywordLike("REVOKE") ||
		p.Token.IsKeywordLike("ANALYZE"):
		return p.parseDDL()
	case p.Token.IsKeywordLike("CALL"):
		return p.parseOtherStatement()
	}

	panic(p.errorfAtToken(&p.Token, "unexpected token: %s", p.Token.Kind))
}

func (p *Parser) parseOtherStatement() ast.Statement {
	switch {
	case p.Token.IsKeywordLike("CALL"):
		return p.parseCall()
	}

	panic(p.errorfAtToken(&p.Token, "unexpected token: %s", p.Token.Kind))
}

func (p *Parser) parseCall() *ast.Call {
	pos := p.expectKeywordLike("CALL").Pos
	name := p.parsePath()
	p.expect("(")

	var args []ast.TVFArg
	if p.Token.Kind != ")" {
		args = parseCommaSeparatedList(p, p.parseTVFArg)
	}

	rparen := p.expect(")").Pos

	return &ast.Call{
		Call:   pos,
		Rparen: rparen,
		Name:   name,
		Args:   args,
	}
}

func parseStatements[T ast.Node](p *Parser, doParse func() T, wrapBad func(*ast.BadNode) T) []T {
	var nodes []T
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind == ";" {
			if bad := p.nextTokenAfterSemicolonRecover(); bad != nil {
				nodes = append(nodes, wrapBad(bad))
				break
			}
			continue
		}

		nodes = append(nodes, doParse())

		if p.Token.Kind != ";" {
			break
		}
	}
	return nodes
}

// ================================================================================
//
// SELECT
//
// ================================================================================

func (p *Parser) parseQueryStatement() (stmt *ast.QueryStatement) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			// When parsing is failed on tryParseHint, the result of these methods are discarded
			// because they are concrete structs and we cannot fill them with *ast.BadNode.
			stmt = &ast.QueryStatement{
				Query: &ast.BadQueryExpr{BadNode: p.handleParseStatementError(r, l)},
			}
		}
	}()

	hint := p.tryParseHint()
	return p.parseQueryStatementInternal(hint)
}

func (p *Parser) parseQueryStatementInternal(hint *ast.Hint) (stmt *ast.QueryStatement) {
	// Can be a *ast.BadQueryExpr and won't panic
	query := p.parseQueryExpr()

	return &ast.QueryStatement{
		Hint:  hint,
		Query: query,
	}
}

func (p *Parser) parsePipeOperator() ast.PipeOperator {
	pos := p.expect("|>").Pos
	switch {
	case p.Token.Kind == "SELECT":
		p.nextToken()

		allOrDistinct := p.tryParseAllOrDistinct()
		as := p.tryParseSelectAs()
		results := p.parseSelectResults()

		return &ast.PipeSelect{
			Pipe:          pos,
			AllOrDistinct: allOrDistinct,
			As:            as,
			Results:       results,
		}
	case p.Token.Kind == "WHERE":
		p.nextToken()
		expr := p.parseExpr()
		return &ast.PipeWhere{
			Pipe: pos,
			Expr: expr,
		}
	case p.Token.Kind == "AS":
		p.nextToken()
		return &ast.PipeAs{Pipe: pos, Alias: p.parseIdent()}
	case p.Token.IsKeywordLike("DROP"):
		p.nextToken()
		columns := []*ast.Ident{p.parseIdent()}
		for p.Token.Kind == "," {
			p.nextToken()
			// Pipe operators permit a trailing comma before a closing parenthesis, next pipe, statement separator, or EOF.
			if p.Token.Kind == ")" || p.Token.Kind == "|>" || p.Token.Kind == ";" || p.Token.Kind == token.TokenEOF {
				break
			}
			columns = append(columns, p.parseIdent())
		}
		return &ast.PipeDrop{
			Pipe:    pos,
			Columns: columns,
		}
	case p.Token.Kind == "SET":
		p.nextToken()
		items := []*ast.PipeSetItem{p.parsePipeSetItem()}
		for p.Token.Kind == "," {
			p.nextToken()
			// Pipe operators permit a trailing comma before a closing parenthesis, next pipe, statement separator, or EOF.
			if p.Token.Kind == ")" || p.Token.Kind == "|>" || p.Token.Kind == ";" || p.Token.Kind == token.TokenEOF {
				break
			}
			items = append(items, p.parsePipeSetItem())
		}
		return &ast.PipeSet{Pipe: pos, Items: items}
	case p.Token.Kind == "LIMIT":
		p.nextToken()
		return &ast.PipeLimit{
			Pipe:   pos,
			Count:  p.parseIntValue(),
			Offset: p.tryParseOffset(),
		}
	default:
		panic(p.errorfAtToken(&p.Token, "expected pipe operator name, but: %q", p.Token.AsString))
	}
}

func (p *Parser) parsePipeSetItem() *ast.PipeSetItem {
	column := p.parseIdent()
	equal := p.expect("=").Pos
	expr := p.parseExpr()
	return &ast.PipeSetItem{Column: column, Equal: equal, Expr: expr}
}

// parsePipeOperators parses pipe operators, which can be empty.
func (p *Parser) parsePipeOperators() []ast.PipeOperator {
	var pipeOps []ast.PipeOperator
	for p.Token.Kind == "|>" {
		pipeOps = append(pipeOps, p.parsePipeOperator())
	}
	return pipeOps
}

// parseQuery consumes ORDER BY, LIMIT, and pipe operators.
func (p *Parser) parseQuery() *ast.Query {
	with := p.tryParseWith()

	if p.Token.Kind == "WITH" {
		panic(p.errorfAtToken(&p.Token, "expect query expression, but unexpected WITH"))
	}

	query := p.parseQueryExpr()

	// If nested query expression is *ast.Query(with suffix), merge parsed WITH into it to avoid deep nest.
	if q, ok := query.(*ast.Query); ok {
		return &ast.Query{
			With:          with,
			Query:         q.Query,
			OrderBy:       q.OrderBy,
			Limit:         q.Limit,
			ForUpdate:     q.ForUpdate,
			PipeOperators: q.PipeOperators,
		}
	}

	orderBy := p.tryParseOrderBy()
	limit := p.tryParseLimit()
	forUpdate := p.tryParseForUpdate()
	pipeOps := p.parsePipeOperators()

	return &ast.Query{
		With:          with,
		Query:         query,
		OrderBy:       orderBy,
		Limit:         limit,
		ForUpdate:     forUpdate,
		PipeOperators: pipeOps,
	}
}

func (p *Parser) tryParseForUpdate() *ast.ForUpdate {
	if p.Token.Kind != "FOR" {
		return nil
	}

	forPos := p.expect("FOR").Pos
	update := p.expectKeywordLike("UPDATE").Pos

	return &ast.ForUpdate{
		For:    forPos,
		Update: update,
	}
}

func (p *Parser) tryParseHint() *ast.Hint {
	if p.Token.Kind != "@" {
		return nil
	}

	atmark := p.Token.Pos
	p.nextToken()
	p.expect("{")
	records := []*ast.HintRecord{p.parseHintRecord()}
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
		records = append(records, p.parseHintRecord())
	}
	rbrace := p.expect("}").Pos
	return &ast.Hint{
		Atmark:  atmark,
		Rbrace:  rbrace,
		Records: records,
	}
}

func (p *Parser) parseHintRecord() *ast.HintRecord {
	key := p.parsePath()
	p.expect("=")
	value := p.parseExpr()
	return &ast.HintRecord{
		Key:   key,
		Value: value,
	}
}

func (p *Parser) tryParseWith() *ast.With {
	if p.Token.Kind != "WITH" {
		return nil
	}
	pos := p.Token.Pos
	p.nextToken()
	ctes := parseCommaSeparatedList(p, p.parseCTE)

	return &ast.With{
		With: pos,
		CTEs: ctes,
	}
}

func (p *Parser) parseCTE() *ast.CTE {
	name := p.parseIdent()
	p.expect("AS")
	p.expect("(")
	query := p.parseQueryExpr()
	rparen := p.expect(")").Pos
	return &ast.CTE{
		Name:      name,
		QueryExpr: query,
		Rparen:    rparen,
	}
}

func (p *Parser) parseQueryExpr() (query ast.QueryExpr) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			query = p.handleParseQueryExprError(false, r, l)
		}
	}()

	// If WITH is appeared, it is treated as an outer node than compound query.
	if p.Token.Kind == "WITH" {
		return p.parseQuery()
	}

	query = p.parseSimpleQueryExpr()

	// If the query is directly followed by ORDER BY, LIMIT or pipe operators, it won't be a compound query
	switch p.Token.Kind {
	case "ORDER", "LIMIT", "FOR", "|>":
		return p.parseQueryExprSuffix(query)
	}

	for {
		var op ast.SetOp
		switch p.Token.Kind {
		case "UNION":
			op = ast.SetOpUnion
		case "INTERSECT":
			op = ast.SetOpIntersect
		case "EXCEPT":
			op = ast.SetOpExcept
		}

		if op == "" {
			break
		}

		opTok := p.Token
		p.nextToken()

		allOrDistinct := p.parseAllOrDistinct()

		right := p.parseSimpleQueryExpr()
		if c, ok := query.(*ast.CompoundQuery); ok {
			if c.Op != op || c.AllOrDistinct != allOrDistinct {
				p.panicfAtToken(&opTok, "all set operator at the same level must be the same, or wrap (...)")
			}
			c.Queries = append(c.Queries, right)
		} else {
			query = &ast.CompoundQuery{
				Op:            op,
				AllOrDistinct: allOrDistinct,
				Queries:       []ast.QueryExpr{query, right},
			}
		}
	}

	// LIMIT, ORDER BY, pipe operators can be placed after a compound query.
	return p.parseQueryExprSuffix(query)
}

func (p *Parser) parseFromQuery() *ast.FromQuery {
	if p.Token.Kind != "FROM" {
		panic(p.errorfAtToken(&p.Token, "expected 'FROM', got %s", p.Token.AsString))
	}
	from := p.tryParseFrom()

	// Although it can be parsed, it is better to reject invalid GoogleSQL queries.
	switch p.Token.Kind {
	case "ORDER":
		panic(p.errorfAtToken(&p.Token, "syntax error: ORDER BY not supported after FROM query; Consider using pipe operator `|> ORDER BY` or parentheses around the FROM query."))
	case "LIMIT":
		panic(p.errorfAtToken(&p.Token, "syntax error: LIMIT not supported after FROM query; Consider using pipe operator `|> LIMIT` or parentheses around the FROM query."))
	}

	return &ast.FromQuery{From: from}
}

// parseSimpleQueryExpr parses simple QueryExpr, which can be wrapped in Query or CompoundQuery.
func (p *Parser) parseSimpleQueryExpr() (query ast.QueryExpr) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			query = p.handleParseQueryExprError(true, r, l)
		}
	}()

	switch p.Token.Kind {
	// FROM and SELECT are the most primitive query form
	case "FROM":
		return p.parseFromQuery()
	case "SELECT":
		return p.parseSelect()
	case "(": // Query with paren
		lparen := p.expect("(").Pos
		q := p.parseQueryExpr()
		rparen := p.expect(")").Pos
		return &ast.SubQuery{
			Lparen: lparen,
			Rparen: rparen,
			Query:  q,
		}
	default:
		panic(p.errorfAtToken(&p.Token, `expected beginning of simple query "(", SELECT, FROM, but: %q`, p.Token.AsString))
	}
}

func (p *Parser) parseSelect() *ast.Select {
	sel := p.expect("SELECT").Pos
	allOrDistinct := p.tryParseAllOrDistinct()
	selectAs := p.tryParseSelectAs()
	results := p.parseSelectResults()
	from := p.tryParseFrom()
	where := p.tryParseWhere()
	groupBy := p.tryParseGroupBy()
	having := p.tryParseHaving()

	return &ast.Select{
		Select:        sel,
		AllOrDistinct: allOrDistinct,
		As:            selectAs,
		Results:       results,
		From:          from,
		Where:         where,
		GroupBy:       groupBy,
		Having:        having,
	}
}

func (p *Parser) tryParseSelectAs() ast.SelectAs {
	if p.Token.Kind != "AS" {
		return nil
	}
	pos := p.expect("AS").Pos

	switch {
	case p.Token.Kind == "STRUCT":
		structPos := p.expect("STRUCT").Pos
		return &ast.AsStruct{
			As:     pos,
			Struct: structPos,
		}
	case p.lookaheadSelectAsValue():
		valuePos := p.expectKeywordLike("VALUE").Pos
		return &ast.AsValue{
			As:    pos,
			Value: valuePos,
		}
	default:
		namedType := p.parseNamedType()
		return &ast.AsTypeName{
			As:       pos,
			TypeName: namedType,
		}
	}
}

func (p *Parser) lookaheadSelectAsValue() bool {
	if !p.Token.IsKeywordLike("VALUE") {
		return false
	}

	lexer := p.cloneLexer()
	lexer.nextToken(true)
	return lexer.Token.Kind != "."
}

func (p *Parser) parseSelectResults() []ast.SelectItem {
	results := []ast.SelectItem{p.parseSelectItem()}
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
		if p.Token.Kind == token.TokenEOF || p.Token.Kind == "FROM" || p.Token.Kind == ")" || p.Token.Kind == "|>" || p.Token.Kind == ";" {
			break
		}
		results = append(results, p.parseSelectItem())
	}
	return results
}

// lookaheadStarModifierExcept is needed to distinct "* EXCEPT (columns)" and "* EXCEPT {ALL|DISTINCT}".
func (p *Parser) lookaheadStarModifierExcept() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if p.Token.Kind != "EXCEPT" {
		return false
	}
	p.nextToken()
	return p.Token.Kind == "("
}

func (p *Parser) tryParseStarModifierExcept() *ast.StarModifierExcept {
	if !p.lookaheadStarModifierExcept() {
		return nil
	}

	pos := p.expect("EXCEPT").Pos
	p.expect("(")
	columns := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos

	return &ast.StarModifierExcept{
		Except:  pos,
		Rparen:  rparen,
		Columns: columns,
	}
}

func (p *Parser) parseStarModifierReplaceItem() *ast.StarModifierReplaceItem {
	expr := p.parseExpr()
	p.expect("AS")
	name := p.parseIdent()

	return &ast.StarModifierReplaceItem{
		Expr: expr,
		Name: name,
	}
}

func (p *Parser) tryParseStarModifierReplace() *ast.StarModifierReplace {
	if !p.Token.IsKeywordLike("REPLACE") {
		return nil
	}

	pos := p.expectKeywordLike("REPLACE").Pos
	p.expect("(")
	columns := parseCommaSeparatedList(p, p.parseStarModifierReplaceItem)
	rparen := p.expect(")").Pos

	return &ast.StarModifierReplace{
		Replace: pos,
		Rparen:  rparen,
		Columns: columns,
	}
}

func (p *Parser) parseSelectItem() ast.SelectItem {
	if p.Token.Kind == "*" {
		pos := p.expect("*").Pos
		except := p.tryParseStarModifierExcept()
		replace := p.tryParseStarModifierReplace()
		return &ast.Star{
			Star:    pos,
			Except:  except,
			Replace: replace,
		}
	}

	expr := p.parseExpr()
	if as := p.tryParseAsAlias(withOptionalAs); as != nil {
		return &ast.Alias{
			Expr: expr,
			As:   as,
		}
	}

	if p.Token.Kind == "." {
		p.nextToken()
		pos := p.expect("*").Pos
		except := p.tryParseStarModifierExcept()
		replace := p.tryParseStarModifierReplace()
		return &ast.DotStar{
			Star:    pos,
			Expr:    expr,
			Except:  except,
			Replace: replace,
		}
	}

	return &ast.ExprSelectItem{
		Expr: expr,
	}
}

type withAs bool

const (
	withRequiredAs withAs = true
	withOptionalAs withAs = false
)

func (p *Parser) tryParseAsAlias(requiredAs withAs) *ast.AsAlias {
	pos := p.Token.Pos

	if p.Token.Kind == "AS" {
		p.nextToken()
		id := p.parseIdent()
		return &ast.AsAlias{
			As:    pos,
			Alias: id,
		}
	}

	if requiredAs {
		return nil
	}

	if p.Token.Kind == token.TokenIdent {
		id := p.parseIdent()
		return &ast.AsAlias{
			As:    token.InvalidPos,
			Alias: id,
		}
	}

	return nil
}

func (p *Parser) tryParseFrom() *ast.From {
	if p.Token.Kind != "FROM" {
		return nil
	}
	from := p.expect("FROM").Pos

	join := p.parseTableExpr(
		/* toplevel */ true,
	)

	return &ast.From{
		From:   from,
		Source: join,
	}
}

func (p *Parser) tryParseWhere() *ast.Where {
	if p.Token.Kind != "WHERE" {
		return nil
	}
	return p.parseWhere()
}

func (p *Parser) parseWhere() *ast.Where {
	pos := p.expect("WHERE").Pos
	expr := p.parseExpr()
	return &ast.Where{
		Where: pos,
		Expr:  expr,
	}
}

func (p *Parser) tryParseGroupBy() *ast.GroupBy {
	if p.Token.Kind != "GROUP" {
		return nil
	}
	pos := p.expect("GROUP").Pos
	hint := p.tryParseHint()
	p.expect("BY")
	exprs := parseCommaSeparatedList(p, p.parseExpr)

	return &ast.GroupBy{
		Group: pos,
		Hint:  hint,
		Exprs: exprs,
	}
}

func (p *Parser) tryParseHaving() *ast.Having {
	if p.Token.Kind != "HAVING" {
		return nil
	}
	pos := p.expect("HAVING").Pos
	expr := p.parseExpr()
	return &ast.Having{
		Having: pos,
		Expr:   expr,
	}
}

// parseQueryExprSuffix wraps QueryExpr if it is followed by ORDER BY, LIMIT, and/or pipe operators.
// It must not be called to *ast.Query itself because *ast.Query already consumes its suffix.
func (p *Parser) parseQueryExprSuffix(e ast.QueryExpr) ast.QueryExpr {
	// Query already consumes suffixes and currently it should be a logic bug.
	if _, ok := e.(*ast.Query); ok {
		panic(p.errorfAtToken(&p.Token, "invalid state of repeated processing of suffix of ast.Query. It is suspected a bug."))
	}

	orderBy := p.tryParseOrderBy()
	limit := p.tryParseLimit()
	forUpdate := p.tryParseForUpdate()

	pipeOps := p.parsePipeOperators()

	if orderBy == nil && limit == nil && forUpdate == nil && len(pipeOps) == 0 {
		return e
	}
	return &ast.Query{
		Query:         e,
		OrderBy:       orderBy,
		Limit:         limit,
		ForUpdate:     forUpdate,
		PipeOperators: pipeOps,
	}
}

func (p *Parser) tryParseAllOrDistinct() ast.AllOrDistinct {
	switch p.Token.Kind {
	case "ALL":
		p.nextToken()
		return ast.AllOrDistinctAll
	case "DISTINCT":
		p.nextToken()
		return ast.AllOrDistinctDistinct
	default:
		// not specified
		return ""
	}
}

func (p *Parser) lookaheadSetOp() bool {
	switch p.Token.Kind {
	case "UNION", "INTERSECT", "EXCEPT":
		return true
	}
	return false
}

func (p *Parser) parseSetOp() (ast.SetOp, token.Token) {
	var op ast.SetOp
	opTok := p.Token
	switch p.Token.Kind {
	case "UNION":
		op = ast.SetOpUnion
	case "INTERSECT":
		op = ast.SetOpIntersect
	case "EXCEPT":
		op = ast.SetOpExcept
	default:
		p.panicfAtToken(&p.Token, "expected: UNION, INTERSECT, EXCEPT, but: %s", p.Token.Kind)
	}
	p.nextToken()
	return op, opTok
}

func (p *Parser) parseAllOrDistinct() ast.AllOrDistinct {
	if p.Token.Kind != "ALL" && p.Token.Kind != "DISTINCT" {
		p.panicfAtToken(&p.Token, "expected token: ALL, DISTINCT, but: %s", p.Token.Kind)
	}

	return p.tryParseAllOrDistinct()
}
func (p *Parser) tryParseOrderBy() *ast.OrderBy {
	if p.Token.Kind != "ORDER" {
		return nil
	}

	pos := p.expect("ORDER").Pos
	p.expect("BY")

	items := parseCommaSeparatedList(p, p.parseOrderByItem)

	return &ast.OrderBy{
		Order: pos,
		Items: items,
	}
}

func (p *Parser) parseOrderByItem() *ast.OrderByItem {
	expr := p.parseExpr()
	collate := p.tryParseCollate()
	dir, dirPos := p.tryParseDirection()

	return &ast.OrderByItem{
		DirPos:  dirPos,
		Expr:    expr,
		Collate: collate,
		Dir:     dir,
	}
}

func (p *Parser) tryParseCollate() *ast.Collate {
	if p.Token.Kind != "COLLATE" {
		return nil
	}
	pos := p.expect("COLLATE").Pos
	value := p.parseStringValue()
	return &ast.Collate{
		Collate: pos,
		Value:   value,
	}
}

func (p *Parser) tryParseDirection() (ast.Direction, token.Pos) {
	var dir ast.Direction
	dirPos := token.InvalidPos
	switch p.Token.Kind {
	case "ASC":
		dirPos = p.expect("ASC").Pos
		dir = ast.DirectionAsc
	case "DESC":
		dirPos = p.expect("DESC").Pos
		dir = ast.DirectionDesc
	}

	return dir, dirPos
}

func (p *Parser) tryParseLimit() *ast.Limit {
	if p.Token.Kind != "LIMIT" {
		return nil
	}

	pos := p.expect("LIMIT").Pos
	count := p.parseIntValue()
	offset := p.tryParseOffset()

	return &ast.Limit{
		Limit:  pos,
		Count:  count,
		Offset: offset,
	}
}

func (p *Parser) tryParseOffset() *ast.Offset {
	if !p.Token.IsKeywordLike("OFFSET") {
		return nil
	}
	pos := p.expectKeywordLike("OFFSET").Pos
	value := p.parseIntValue()
	return &ast.Offset{
		Offset: pos,
		Value:  value,
	}
}

// ================================================================================
//
// JOIN
//
// ================================================================================

func (p *Parser) parseTableExpr(toplevel bool) ast.TableExpr {
	needJoin := !toplevel
	join := p.parseSimpleTableExpr()
	for {
		if needJoin {
			switch j := join.(type) {
			case *ast.Join:
				needJoin = false
			case *ast.SubQueryTableExpr:
				needJoin = j.As == nil
			}
		}

		op := ast.InnerJoin
		switch p.Token.Kind {
		case "INNER":
			p.nextToken()
			needJoin = true
		case "CROSS":
			p.nextToken()
			op = ast.CrossJoin
			needJoin = true
		case "FULL":
			p.nextToken()
			if p.Token.Kind == "OUTER" {
				p.nextToken()
			}
			op = ast.FullOuterJoin
			needJoin = true
		case "LEFT":
			p.nextToken()
			if p.Token.Kind == "OUTER" {
				p.nextToken()
			}
			op = ast.LeftOuterJoin
			needJoin = true
		case "RIGHT":
			p.nextToken()
			if p.Token.Kind == "OUTER" {
				p.nextToken()
			}
			op = ast.RightOuterJoin
			needJoin = true
		}

		if toplevel && p.Token.Kind == "," {
			op = ast.CommaJoin
		}

		var method ast.JoinMethod
		if op != ast.CommaJoin {
			switch p.Token.Kind {
			case "HASH":
				p.nextToken()
				method = ast.HashJoinMethod
				needJoin = true
			case "LOOKUP":
				p.nextToken()
				method = ast.LookupJoinMethod
				needJoin = true
			}
		}

		switch {
		case needJoin:
			p.expect("JOIN")
			needJoin = false
		case op == ast.CommaJoin || p.Token.Kind == "JOIN":
			p.nextToken()
		default:
			return join
		}

		hint := p.tryParseHint()
		right := p.parseSimpleTableExpr()

		var cond ast.JoinCondition
		if op != ast.CrossJoin && op != ast.CommaJoin {
			switch right.(type) {
			case *ast.PathTableExpr, *ast.Unnest:
				cond = p.tryParseJoinCondition()
			default:
				cond = p.parseJoinCondition()
			}
		}

		join = &ast.Join{
			Op:     op,
			Method: method,
			Hint:   hint,
			Left:   join,
			Right:  right,
			Cond:   cond,
		}
	}
}

func (p *Parser) parseSimpleTableExpr() ast.TableExpr {
	if p.lookaheadSubQuery() {
		lparen := p.expect("(").Pos
		query := p.parseQueryExpr()
		rparen := p.expect(")").Pos
		as := p.tryParseAsAlias(withOptionalAs)
		return p.parseTableExprSuffix(&ast.SubQueryTableExpr{
			Lparen: lparen,
			Rparen: rparen,
			Query:  query,
			As:     as,
		})
	}

	if p.Token.Kind == "(" {
		lparen := p.expect("(").Pos
		join := p.parseTableExpr(
			/* toplevel */ false,
		)
		rparen := p.expect(")").Pos
		return p.parseTableExprSuffix(&ast.ParenTableExpr{
			Lparen: lparen,
			Rparen: rparen,
			Source: join,
		})
	}

	if p.Token.Kind == "UNNEST" {
		unnest := p.expect("UNNEST").Pos
		p.expect("(")
		expr := p.parseExpr()
		rparen := p.expect(")").Pos
		return p.parseUnnestSuffix(expr, unnest, rparen)
	}

	if p.Token.Kind == "GRAPH_TABLE" {
		graphTable := p.expect("GRAPH_TABLE").Pos
		p.expect("(")
		graphName := p.parsePath()
		query := p.parseGraphTableQuery()
		rparen := p.expect(")").Pos
		as := p.tryParseAsAlias(withOptionalAs)
		return p.parseTableExprSuffix(&ast.GraphTableExpr{
			GraphTable: graphTable,
			GraphName:  graphName,
			Query:      query,
			Rparen:     rparen,
			As:         as,
		})
	}

	if p.Token.Kind == token.TokenIdent {
		ids := p.parseIdentOrPath()
		if p.Token.Kind == "(" {
			return p.parseTVFCallExpr(ids)
		}
		if len(ids) == 1 {
			return p.parseTableNameSuffix(ids[0])
		}
		return p.parsePathTableExprSuffix(&ast.Path{Idents: ids})
	}

	panic(p.errorfAtToken(&p.Token, "expected token: (, UNNEST, GRAPH_TABLE, <ident>, but: %s", p.Token.Kind))
}

func (p *Parser) parseGraphTableQuery() ast.GraphTableQuery {
	// A single MATCH followed by COLUMNS or the GRAPH_TABLE closing parenthesis
	// is the SQL/PGQ form. Other MATCH forms are advanced GQL query blocks.
	if p.lookaheadGraphTableMatch() {
		return p.parseGraphTableMatch()
	}
	return p.parseGQLMultiLinearQueryStatement()
}

func (p *Parser) lookaheadGraphTableMatch() bool {
	if !p.Token.IsKeywordLike("MATCH") {
		return false
	}

	lexer := p.cloneLexer()
	defer func() { p.Lexer = lexer }()

	p.parseGQLMatch()
	return p.Token.IsKeywordLike("COLUMNS") || p.Token.Kind == ")"
}

func (p *Parser) parseGraphTableMatch() *ast.GraphTableMatch {
	match := p.parseGQLMatch()
	var columns *ast.GraphTableColumns
	if p.Token.IsKeywordLike("COLUMNS") {
		columns = p.parseGraphTableColumns()
	}
	return &ast.GraphTableMatch{
		Match:   match,
		Columns: columns,
	}
}

func (p *Parser) parseGraphTableColumns() *ast.GraphTableColumns {
	columns := p.expectKeywordLike("COLUMNS").Pos
	p.expect("(")
	items := parseCommaSeparatedList(p, p.parseSelectItem)
	rparen := p.expect(")").Pos
	return &ast.GraphTableColumns{
		Columns: columns,
		Rparen:  rparen,
		Items:   items,
	}
}

func (p *Parser) parseTVFCallExpr(ids []*ast.Ident) *ast.TVFCallExpr {
	tvf := p.parseTVFCall(ids)
	tvf.As = p.tryParseAsAlias(withOptionalAs)
	tvf.Sample = p.tryParseTableSample()
	return tvf
}

func (p *Parser) parseTVFCall(ids []*ast.Ident) *ast.TVFCallExpr {
	p.expect("(")

	var args []ast.TVFArg
	if p.Token.Kind != ")" {
		for !p.lookaheadNamedArg() {
			args = append(args, p.parseTVFArg())
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
		}
	}

	var namedArgs []*ast.NamedArg
	if p.lookaheadNamedArg() {
		namedArgs = parseCommaSeparatedList(p, p.parseNamedArg)
	}

	rparen := p.expect(")").Pos
	hint := p.tryParseHint()

	return &ast.TVFCallExpr{
		Rparen:    rparen,
		Name:      &ast.Path{Idents: ids},
		Args:      args,
		NamedArgs: namedArgs,
		Hint:      hint,
	}
}

func (p *Parser) parseTVFArg() ast.TVFArg {
	pos := p.Token.Pos
	switch {
	case p.Token.IsKeywordLike("TABLE"):
		p.nextToken()
		path := p.parsePath()

		return &ast.TableArg{
			Table: pos,
			Name:  path,
		}
	case p.Token.IsKeywordLike("MODEL"):
		p.nextToken()
		path := p.parsePath()

		return &ast.ModelArg{
			Model: pos,
			Name:  path,
		}
	default:
		return p.parseExprArg()
	}
}

func (p *Parser) parseIdentOrPath() []*ast.Ident {
	ids := []*ast.Ident{p.parseIdent()}
	for p.Token.Kind == "." {
		p.nextToken()
		ids = append(ids, p.parseIdent())
	}
	return ids
}

func (p *Parser) parseUnnestSuffix(expr ast.Expr, unnest, rparen token.Pos) ast.TableExpr {
	hint := p.tryParseHint()
	as := p.tryParseAsAlias(withOptionalAs)
	withOffset := p.tryParseWithOffset(withOptionalAs)

	return p.parseTableExprSuffix(&ast.Unnest{
		Unnest:     unnest,
		Rparen:     rparen,
		Expr:       expr,
		Hint:       hint,
		As:         as,
		WithOffset: withOffset,
	})
}

func (p *Parser) tryParseWithOffset(requiredAs withAs) *ast.WithOffset {
	if p.Token.Kind != "WITH" {
		return nil
	}

	with := p.expect("WITH").Pos
	offset := p.expectKeywordLike("OFFSET").Pos
	as := p.tryParseAsAlias(requiredAs)

	return &ast.WithOffset{
		With:   with,
		Offset: offset,
		As:     as,
	}
}

func (p *Parser) parseTableNameSuffix(id *ast.Ident) ast.TableExpr {
	hint := p.tryParseHint()
	as := p.tryParseAsAlias(withOptionalAs)
	return p.parseTableExprSuffix(&ast.TableName{
		Table: id,
		Hint:  hint,
		As:    as,
	})
}

func (p *Parser) parsePathTableExprSuffix(id *ast.Path) ast.TableExpr {
	hint := p.tryParseHint()
	as := p.tryParseAsAlias(withOptionalAs)
	withOffset := p.tryParseWithOffset(withOptionalAs)
	return p.parseTableExprSuffix(&ast.PathTableExpr{
		Path:       id,
		Hint:       hint,
		As:         as,
		WithOffset: withOffset,
	})
}

func (p *Parser) parseJoinCondition() ast.JoinCondition {
	switch p.Token.Kind {
	case "ON":
		return p.parseOn()
	case "USING":
		return p.parseUsing()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: ON, USING, but: %s", p.Token.Kind))
}

func (p *Parser) tryParseJoinCondition() ast.JoinCondition {
	if p.Token.Kind != "ON" && p.Token.Kind != "USING" {
		return nil
	}
	return p.parseJoinCondition()
}

func (p *Parser) parseOn() *ast.On {
	pos := p.expect("ON").Pos
	expr := p.parseExpr()
	return &ast.On{
		On:   pos,
		Expr: expr,
	}
}

func (p *Parser) parseUsing() *ast.Using {
	using := p.expect("USING").Pos
	p.expect("(")
	idents := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos
	return &ast.Using{
		Using:  using,
		Rparen: rparen,
		Idents: idents,
	}
}

func (p *Parser) parseTableExprSuffix(join ast.TableExpr) ast.TableExpr {
	sample := p.tryParseTableSample()
	switch j := join.(type) {
	case *ast.Unnest:
		j.Sample = sample
	case *ast.TableName:
		j.Sample = sample
	case *ast.PathTableExpr:
		j.Sample = sample
	case *ast.SubQueryTableExpr:
		j.Sample = sample
	case *ast.ParenTableExpr:
		j.Sample = sample
	case *ast.GraphTableExpr:
		j.Sample = sample
	default:
		panic(fmt.Sprintf("BUG: unexpected join: %#v", join))
	}
	return join
}

func (p *Parser) tryParseTableSample() *ast.TableSample {
	if p.Token.Kind != "TABLESAMPLE" {
		return nil
	}
	pos := p.expect("TABLESAMPLE").Pos

	id := p.expect(token.TokenIdent)
	var method ast.TableSampleMethod
	switch {
	case id.IsIdent("BERNOULLI"):
		method = ast.BernoulliSampleMethod
	case id.IsIdent("RESERVOIR"):
		method = ast.ReservoirSampleMethod
	default:
		p.panicfAtToken(id, "expected identifier: BERNOULLI, RESERVOIR, but: %s", id.Raw)
	}

	size := p.parseTableSampleSize()

	return &ast.TableSample{
		TableSample: pos,
		Method:      method,
		Size:        size,
	}
}

func (p *Parser) parseTableSampleSize() *ast.TableSampleSize {
	lparen := p.expect("(").Pos

	value := p.parseNumValue()
	var unit ast.TableSampleUnit
	switch {
	case p.Token.Kind == "ROWS":
		unit = ast.RowsTableSampleUnit
	case p.Token.IsKeywordLike("PERCENT"):
		unit = ast.PercentTableSampleUnit
	default:
		p.panicfAtToken(&p.Token, "expected token: ROWS, PERCENT, but: %s", p.Token.Kind)
	}
	p.nextToken()

	rparen := p.expect(")").Pos
	return &ast.TableSampleSize{
		Lparen: lparen,
		Rparen: rparen,
		Value:  value,
		Unit:   unit,
	}
}

// ================================================================================
//
// Expr
//
// ================================================================================

func (p *Parser) parseExpr() (expr ast.Expr) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			expr = p.handleParseExprError(r, l)
		}
	}()

	return p.parseOr()
}

func (p *Parser) parseOr() ast.Expr {
	expr := p.parseAnd()
	for {
		var op ast.BinaryOp
		switch p.Token.Kind {
		case "OR":
			op = ast.OpOr
		default:
			return expr
		}
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: p.parseAnd(),
		}
	}
}

func (p *Parser) parseAnd() ast.Expr {
	expr := p.parseNot()
	for {
		var op ast.BinaryOp
		switch p.Token.Kind {
		case "AND":
			op = ast.OpAnd
		default:
			return expr
		}
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: p.parseNot(),
		}
	}
}

func (p *Parser) parseNot() ast.Expr {
	if p.Token.Kind == "NOT" {
		pos := p.Token.Pos
		p.nextToken()
		return &ast.UnaryExpr{
			OpPos: pos,
			Op:    ast.OpNot,
			Expr:  p.parseNot(),
		}
	}

	return p.parseComparison()
}

func (p *Parser) parseComparison() ast.Expr {
	expr := p.parseBitOr()
	var op ast.BinaryOp
	switch p.Token.Kind {
	case "<":
		op = ast.OpLess
	case ">":
		op = ast.OpGreater
	case "<=":
		op = ast.OpLessEqual
	case ">=":
		op = ast.OpGreaterEqual
	case "=":
		op = ast.OpEqual
	case "!=", "<>":
		op = ast.OpNotEqual
	case "LIKE":
		op = ast.OpLike
	case "IN":
		p.nextToken()
		cond := p.parseInCondition()
		return &ast.InExpr{
			Left:  expr,
			Right: cond,
		}
	case "BETWEEN":
		p.nextToken()
		rightStart := p.parseBitOr()
		p.expect("AND")
		rightEnd := p.parseBitOr()
		return &ast.BetweenExpr{
			Left:       expr,
			RightStart: rightStart,
			RightEnd:   rightEnd,
		}
	case "NOT":
		p.nextToken()
		switch p.Token.Kind {
		case "LIKE":
			op = ast.OpNotLike
		case "IN":
			p.nextToken()
			cond := p.parseInCondition()
			return &ast.InExpr{
				Not:   true,
				Left:  expr,
				Right: cond,
			}
		case "BETWEEN":
			p.nextToken()
			rightStart := p.parseBitOr()
			p.expect("AND")
			rightEnd := p.parseBitOr()
			return &ast.BetweenExpr{
				Not:        true,
				Left:       expr,
				RightStart: rightStart,
				RightEnd:   rightEnd,
			}
		default:
			p.panicfAtToken(&p.Token, "expected token: LIKE, IN, but: %s", p.Token.Kind)
		}
	case "IS":
		p.nextToken()
		not := false
		if p.Token.Kind == "NOT" {
			p.nextToken()
			not = true
		}
		pos := p.Token.Pos
		switch p.Token.Kind {
		case "NULL":
			p.nextToken()
			return &ast.IsNullExpr{
				Null: pos,
				Left: expr,
				Not:  not,
			}
		case "TRUE":
			p.nextToken()
			return &ast.IsBoolExpr{
				RightPos: pos,
				Left:     expr,
				Not:      not,
				Right:    true,
			}
		case "FALSE":
			p.nextToken()
			return &ast.IsBoolExpr{
				RightPos: pos,
				Left:     expr,
				Not:      not,
				Right:    false,
			}
		case "DISTINCT":
			p.nextToken()
			p.expect("FROM")
			return &ast.IsDistinctFromExpr{
				Not:   not,
				Left:  expr,
				Right: p.parseBitOr(),
			}
		case token.TokenIdent:
			switch {
			case p.Token.IsKeywordLike("UNKNOWN"):
				p.nextToken()
				return &ast.IsUnknownExpr{
					Unknown: pos,
					Left:    expr,
					Not:     not,
				}
			case p.Token.IsKeywordLike("SOURCE") || p.Token.IsKeywordLike("DESTINATION"):
				isSource := p.Token.IsKeywordLike("SOURCE")
				p.nextToken()
				of := token.InvalidPos
				if p.Token.Kind == "OF" {
					of = p.expect("OF").Pos
				}
				right := p.parseBitOr()
				if isSource {
					return &ast.IsSourceExpr{
						Of:    of,
						Not:   not,
						Left:  expr,
						Right: right,
					}
				}
				return &ast.IsDestinationExpr{
					Of:    of,
					Not:   not,
					Left:  expr,
					Right: right,
				}
			case p.Token.IsKeywordLike("LABELED"):
				p.nextToken()
				label := p.parseGQLLabelExpression()
				return &ast.IsLabeledExpr{
					Not:   not,
					Left:  expr,
					Label: label,
				}
			}
		}
		p.panicfAtToken(&p.Token, "expected token: NULL, TRUE, FALSE, DISTINCT, UNKNOWN, SOURCE, DESTINATION, LABELED, but: %s", p.Token.Kind)
	default:
		return expr
	}
	p.nextToken()
	return &ast.BinaryExpr{
		Left:  expr,
		Op:    op,
		Right: p.parseBitOr(),
	}
}

func (p *Parser) parseInCondition() ast.InCondition {
	if p.lookaheadSubQuery() {
		lparen := p.expect("(").Pos
		query := p.parseQueryExpr()
		rparen := p.expect(")").Pos
		return &ast.SubQueryInCondition{
			Lparen: lparen,
			Rparen: rparen,
			Query:  query,
		}
	}

	if p.Token.Kind == "{" {
		lbrace := p.expect("{").Pos
		graphClause := p.tryParseGQLGraphClause()
		query := p.parseGQLMultiLinearQueryStatement()
		rbrace := p.expect("}").Pos
		return &ast.GQLSubQueryInCondition{
			Lbrace:      lbrace,
			Rbrace:      rbrace,
			GraphClause: graphClause,
			Query:       query,
		}
	}

	if p.Token.Kind == "(" {
		lparen := p.Token.Pos
		p.nextToken()
		exprs := []ast.Expr{p.parseExpr()}
		for p.Token.Kind != token.TokenEOF {
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
			exprs = append(exprs, p.parseExpr())
		}
		rparen := p.expect(")").Pos
		return &ast.ValuesInCondition{
			Lparen: lparen,
			Rparen: rparen,
			Exprs:  exprs,
		}
	}

	if p.Token.Kind == "UNNEST" {
		unnest := p.Token.Pos
		p.nextToken()
		p.expect("(")
		e := p.parseExpr()
		rparen := p.expect(")").Pos
		return &ast.UnnestInCondition{
			Unnest: unnest,
			Rparen: rparen,
			Expr:   e,
		}
	}

	panic(p.errorfAtToken(&p.Token, "expected token (, UNNEST, but: %s", p.Token.Kind))
}

func (p *Parser) parseBitOr() ast.Expr {
	expr := p.parseBitXor()
	for p.Token.Kind == "|" {
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    ast.OpBitOr,
			Right: p.parseBitXor(),
		}
	}
	return expr
}

func (p *Parser) parseBitXor() ast.Expr {
	expr := p.parseBitAnd()
	for p.Token.Kind == "^" {
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    ast.OpBitXor,
			Right: p.parseBitAnd(),
		}
	}
	return expr
}

func (p *Parser) parseBitAnd() ast.Expr {
	expr := p.parseBitShift()
	for p.Token.Kind == "&" {
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    ast.OpBitAnd,
			Right: p.parseBitShift(),
		}
	}
	return expr
}

func (p *Parser) parseBitShift() ast.Expr {
	expr := p.parseAddSub()
	for {
		var op ast.BinaryOp
		switch p.Token.Kind {
		case "<<":
			op = ast.OpBitLeftShift
		case ">>":
			op = ast.OpBitRightShift
		default:
			return expr
		}
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: p.parseAddSub(),
		}
	}
}

func (p *Parser) parseAddSub() ast.Expr {
	expr := p.parseMulDiv()
	for {
		var op ast.BinaryOp
		switch p.Token.Kind {
		case "+":
			op = ast.OpAdd
		case "-":
			op = ast.OpSub
		default:
			return expr
		}
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: p.parseMulDiv(),
		}
	}
}

func (p *Parser) parseMulDiv() ast.Expr {
	expr := p.parseUnary()
	for {
		var op ast.BinaryOp
		switch p.Token.Kind {
		case "*":
			op = ast.OpMul
		case "/":
			op = ast.OpDiv
		case "||":
			op = ast.OpConcat
		default:
			return expr
		}
		p.nextToken()
		expr = &ast.BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: p.parseUnary(),
		}
	}
}

func (p *Parser) parseUnary() ast.Expr {
	var op ast.UnaryOp
	switch p.Token.Kind {
	case "+":
		op = ast.OpPlus
	case "-":
		op = ast.OpMinus
	case "~":
		op = ast.OpBitNot
	default:
		return p.parseSelector()
	}
	pos := p.Token.Pos
	p.nextToken()

	e := p.parseUnary()
	if op != ast.OpBitNot {
		switch e := e.(type) {
		case *ast.IntLiteral:
			if e.Value[0] != '+' && e.Value[0] != '-' {
				e.ValuePos = pos
				e.Value = string(op) + e.Value
				return e
			}
		case *ast.FloatLiteral:
			if e.Value[0] != '+' && e.Value[0] != '-' {
				e.ValuePos = pos
				e.Value = string(op) + e.Value
				return e
			}
		}
	}

	return &ast.UnaryExpr{
		OpPos: pos,
		Op:    op,
		Expr:  e,
	}
}

func (p *Parser) parseSelector() ast.Expr {
	expr := p.parseLit()
	for {
		switch p.Token.Kind {
		case ".":
			lexer := p.cloneLexer()
			p.nextToken()
			if p.Token.Kind == "*" { // expr.* case
				p.Lexer = lexer
				return expr
			}

			ident := p.parseIdent()
			switch e := expr.(type) {
			case *ast.Ident:
				expr = &ast.Path{
					Idents: []*ast.Ident{e, ident},
				}
			case *ast.Path:
				e.Idents = append(e.Idents, ident)
			default:
				expr = &ast.SelectorExpr{
					Expr:  expr,
					Ident: ident,
				}
			}
		case "[":
			p.nextToken()
			index := p.parseIndexSpecifier()
			rbrack := p.expect("]").Pos
			expr = &ast.IndexExpr{
				Rbrack: rbrack,
				Expr:   expr,
				Index:  index,
			}
		default:
			return expr
		}
	}
}

func (p *Parser) parseIndexSpecifier() ast.SubscriptSpecifier {
	pos := p.Token.Pos
	switch {
	case p.Token.IsIdent("OFFSET"), p.Token.IsIdent("ORDINAL"),
		p.Token.IsIdent("SAFE_OFFSET"), p.Token.IsIdent("SAFE_ORDINAL"):
		var keyword ast.PositionKeyword
		switch {
		case p.Token.IsIdent("OFFSET"):
			keyword = ast.PositionKeywordOffset
		case p.Token.IsIdent("ORDINAL"):
			keyword = ast.PositionKeywordOrdinal
		case p.Token.IsIdent("SAFE_OFFSET"):
			keyword = ast.PositionKeywordSafeOffset
		case p.Token.IsIdent("SAFE_ORDINAL"):
			keyword = ast.PositionKeywordSafeOrdinal

		}
		p.nextToken()
		p.expect("(")
		expr := p.parseExpr()
		rparen := p.expect(")").Pos

		return &ast.SubscriptSpecifierKeyword{
			KeywordPos: pos,
			Keyword:    keyword,
			Rparen:     rparen,
			Expr:       expr,
		}
	default:
		expr := p.parseExpr()
		return &ast.ExprArg{Expr: expr}
	}
}

func (p *Parser) parseLit() ast.Expr {
	switch p.Token.Kind {
	case "NULL":
		return p.parseNullLiteral()
	case "TRUE", "FALSE":
		return p.parseBoolLiteral()
	case token.TokenInt:
		return p.parseIntLiteral()
	case token.TokenFloat:
		return p.parseFloatLiteral()
	case token.TokenString:
		return p.parseStringLiteral()
	case token.TokenBytes:
		return p.parseBytesLiteral()
	case token.TokenParam:
		return p.parseParam()
	case "CASE":
		return p.parseCaseExpr()
	case "IF":
		return p.parseIfExpr()
	case "CAST":
		return p.parseCastExpr()
	case "EXISTS":
		return p.parseExistsSubQuery()
	case "EXTRACT":
		return p.parseExtractExpr()
	case "WITH":
		return p.parseWithExpr()
	case "ARRAY":
		return p.parseArrayLiteralOrSubQuery()
	case "STRUCT":
		return p.parseStructLiteral()
	case "[":
		return p.parseSimpleArrayLiteral()
	case "(":
		return p.parseParenExpr()
	case "NEW":
		return p.parseNewConstructors()
	// In parser level, it is a valid ast.Expr, but it is semantically valid only in ast.BracedConstructorFieldExpr.
	case "{":
		return p.parseBracedConstructor()
	case "INTERVAL":
		return p.parseIntervalLiteral()
	case token.TokenIdent:
		id := p.Token
		switch {
		case id.IsKeywordLike("SAFE_CAST"):
			return p.parseCastExpr()
		case id.IsKeywordLike("REPLACE_FIELDS"):
			return p.parseReplaceFieldsExpr()
		case id.IsKeywordLike("VALUE"):
			// VALUE is non-reserved, so look ahead for the `VALUE hint? {` form before choosing the GQL subquery parser.
			if p.lookaheadValueGQLSubQuery() {
				return p.parseValueGQLSubQuery()
			}
		}

		if p.lookaheadCallExpr() {
			return p.parseCallLike()
		}

		p.nextToken()
		switch p.Token.Kind {
		case token.TokenString:
			if id.IsKeywordLike("DATE") {
				return p.parseDateLiteral(id)
			}
			if id.IsKeywordLike("TIMESTAMP") {
				return p.parseTimestampLiteral(id)
			}
			if id.IsKeywordLike("NUMERIC") {
				return p.parseNumericLiteral(id)
			}
			if id.IsKeywordLike("JSON") {
				return p.parseJSONLiteral(id)
			}
		}
		return &ast.Ident{
			NamePos: id.Pos,
			NameEnd: id.End,
			Name:    id.AsString,
		}
	}

	panic(p.errorfAtToken(&p.Token, "unexpected token: %s", p.Token.Kind))
}

func (p *Parser) lookaheadCallExpr() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	for {
		if p.Token.Kind != token.TokenIdent {
			return false
		}

		p.nextToken()
		switch p.Token.Kind {
		case "(":
			return true
		case ".":
			p.nextToken()
		default:
			return false
		}
	}
}

// parseCallLike parses after identifier part of function call like structures.
func (p *Parser) parseCallLike() ast.Expr {
	id := p.Token
	path := p.parsePath()
	p.expect("(")
	if len(path.Idents) == 1 && id.IsIdent("COUNT") && p.Token.Kind == "*" {
		p.nextToken()
		rparen := p.expect(")").Pos
		return &ast.CountStarExpr{
			Count:  path.Pos(),
			Rparen: rparen,
		}
	}

	distinct := false
	if p.Token.Kind == "DISTINCT" {
		p.nextToken()
		distinct = true
	}

	var args []ast.Arg
	if p.Token.Kind != ")" {
		for p.Token.Kind != token.TokenEOF && !p.lookaheadNamedArg() {
			args = append(args, p.parseArg())
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
		}
	}

	// https://github.com/google/zetasql/blob/master/docs/functions-reference.md#named-arguments
	// You cannot specify positional arguments after named arguments.
	var namedArgs []*ast.NamedArg
	for {
		namedArg := p.tryParseNamedArg()
		if namedArg == nil {
			break
		}
		namedArgs = append(namedArgs, namedArg)
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
	}

	nullHandling := p.tryParseNullHandlingModifier()
	having := p.tryParseHavingModifier()
	orderBy := p.tryParseOrderBy()
	limit := p.tryParseLimit()

	rparen := p.expect(")").Pos
	hint := p.tryParseHint()

	return &ast.CallExpr{
		Rparen:       rparen,
		Func:         path,
		Distinct:     distinct,
		Args:         args,
		NamedArgs:    namedArgs,
		NullHandling: nullHandling,
		Having:       having,
		OrderBy:      orderBy,
		Limit:        limit,
		Hint:         hint,
	}
}

func (p *Parser) lookaheadNamedArg() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if p.Token.Kind != token.TokenIdent {
		return false
	}
	p.parseIdent()
	return p.Token.Kind == "=>"
}

func (p *Parser) parseNamedArg() *ast.NamedArg {
	name := p.parseIdent()
	p.expect("=>")
	value := p.parseExpr()

	return &ast.NamedArg{
		Name:  name,
		Value: value,
	}
}

func (p *Parser) tryParseNamedArg() *ast.NamedArg {
	if !p.lookaheadNamedArg() {
		return nil
	}

	return p.parseNamedArg()
}

func (p *Parser) lookaheadLambdaArg() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	switch p.Token.Kind {
	case "(":
		p.nextToken()
		if p.Token.Kind != token.TokenIdent {
			return false
		}
		p.nextToken()

		for p.Token.Kind != ")" {
			if p.Token.Kind != "," {
				return false
			}
			p.nextToken()

			if p.Token.Kind != token.TokenIdent {
				return false
			}
			p.nextToken()
		}
		p.nextToken()

		return p.Token.Kind == "->"
	case token.TokenIdent:
		p.nextToken()
		return p.Token.Kind == "->"
	default:
		return false
	}
}

func (p *Parser) parseLambdaArg() *ast.LambdaArg {
	lparen := token.InvalidPos
	var args []*ast.Ident
	if p.Token.Kind == "(" {
		lparen = p.expect("(").Pos
		args = parseCommaSeparatedList(p, p.parseIdent)
		p.expect(")")
	} else {
		args = []*ast.Ident{p.parseIdent()}
	}

	p.expect("->")
	expr := p.parseExpr()

	return &ast.LambdaArg{
		Lparen: lparen,
		Args:   args,
		Expr:   expr,
	}
}

func (p *Parser) parseArg() ast.Arg {
	if s := p.tryParseSequenceArg(); s != nil {
		return s
	}
	if p.lookaheadLambdaArg() {
		return p.parseLambdaArg()
	}
	return p.parseExprArg()
}

func (p *Parser) tryParseSequenceArg() *ast.SequenceArg {
	if !p.Token.IsKeywordLike("SEQUENCE") {
		return nil
	}

	pos := p.Token.Pos
	p.nextToken()
	e := p.parseExpr()
	return &ast.SequenceArg{
		Sequence: pos,
		Expr:     e,
	}
}

func (p *Parser) parseExprArg() *ast.ExprArg {
	e := p.parseExpr()
	return &ast.ExprArg{
		Expr: e,
	}
}

func (p *Parser) tryParseHavingModifier() ast.HavingModifier {
	if p.Token.Kind != "HAVING" {
		return nil
	}

	having := p.expect("HAVING").Pos

	switch {
	case p.Token.IsKeywordLike("MIN"):
		p.nextToken()
		expr := p.parseExpr()

		return &ast.HavingMin{
			Having: having,
			Expr:   expr,
		}
	case p.Token.IsKeywordLike("MAX"):
		p.nextToken()
		expr := p.parseExpr()

		return &ast.HavingMax{
			Having: having,
			Expr:   expr,
		}
	default:
		panic(p.errorfAtToken(&p.Token, `expect MIN or MAX, but: %v`, p.Token.Kind))
	}
}

func (p *Parser) tryParseNullHandlingModifier() ast.NullHandlingModifier {
	switch p.Token.Kind {
	case "IGNORE":
		ignore := p.expect("IGNORE").Pos
		nulls := p.expect("NULLS").Pos

		return &ast.IgnoreNulls{
			Ignore: ignore,
			Nulls:  nulls,
		}
	case "RESPECT":
		respect := p.expect("RESPECT").Pos
		nulls := p.expect("NULLS").Pos

		return &ast.RespectNulls{
			Respect: respect,
			Nulls:   nulls,
		}
	default:
		return nil
	}
}

func (p *Parser) parseCaseExpr() *ast.CaseExpr {
	pos := p.expect("CASE").Pos
	var expr ast.Expr
	if p.Token.Kind != "WHEN" {
		expr = p.parseExpr()
	}
	whens := []*ast.CaseWhen{p.parseCaseWhen()}
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind != "WHEN" {
			break
		}
		whens = append(whens, p.parseCaseWhen())
	}
	var els *ast.CaseElse
	if p.Token.Kind == "ELSE" {
		els = p.parseCaseElse()
	}
	end := p.expect("END").Pos
	return &ast.CaseExpr{
		Case:   pos,
		EndPos: end,
		Expr:   expr,
		Whens:  whens,
		Else:   els,
	}
}

func (p *Parser) parseCaseWhen() *ast.CaseWhen {
	pos := p.expect("WHEN").Pos
	cond := p.parseExpr()
	p.expect("THEN")
	then := p.parseExpr()
	return &ast.CaseWhen{
		When: pos,
		Cond: cond,
		Then: then,
	}
}

func (p *Parser) parseCaseElse() *ast.CaseElse {
	pos := p.expect("ELSE").Pos
	expr := p.parseExpr()
	return &ast.CaseElse{
		Else: pos,
		Expr: expr,
	}
}

func (p *Parser) parseIfExpr() *ast.IfExpr {
	pos := p.expect("IF").Pos
	p.expect("(")
	expr := p.parseExpr()
	p.expect(",")
	trueResult := p.parseExpr()
	p.expect(",")
	elseResult := p.parseExpr()
	rparen := p.expect(")").Pos

	return &ast.IfExpr{
		If:         pos,
		Rparen:     rparen,
		Expr:       expr,
		TrueResult: trueResult,
		ElseResult: elseResult,
	}
}

func (p *Parser) parseReplaceFieldsArg() *ast.ReplaceFieldsArg {
	expr := p.parseExpr()
	p.expect("AS")
	field := p.parsePath()

	return &ast.ReplaceFieldsArg{
		Expr:  expr,
		Field: field,
	}
}

func (p *Parser) parseReplaceFieldsExpr() *ast.ReplaceFieldsExpr {
	replaceFields := p.expectKeywordLike("REPLACE_FIELDS").Pos
	p.expect("(")
	expr := p.parseExpr()
	p.expect(",")
	fields := parseCommaSeparatedList(p, p.parseReplaceFieldsArg)
	rparen := p.expect(")").Pos

	return &ast.ReplaceFieldsExpr{
		ReplaceFields: replaceFields,
		Rparen:        rparen,
		Expr:          expr,
		Fields:        fields,
	}
}

func (p *Parser) parseCastExpr() *ast.CastExpr {
	if p.Token.Kind != "CAST" && !p.Token.IsKeywordLike("SAFE_CAST") {
		panic(p.errorfAtToken(&p.Token, `expected CAST keyword or SAFE_CAST pseudo keyword, but: %v`, p.Token.Kind))
	}

	var cast token.Pos
	var safe bool
	if p.Token.Kind == "CAST" {
		cast = p.expect("CAST").Pos
	} else {
		cast = p.expectKeywordLike("SAFE_CAST").Pos
		safe = true
	}

	p.expect("(")
	e := p.parseExpr()
	p.expect("AS")
	t := p.parseType()
	rparen := p.expect(")").Pos
	return &ast.CastExpr{
		Cast:   cast,
		Rparen: rparen,
		Safe:   safe,
		Expr:   e,
		Type:   t,
	}
}

func (p *Parser) parseExistsSubQuery() ast.Expr {
	exists := p.expect("EXISTS").Pos
	hint := p.tryParseHint()
	if p.Token.Kind == "{" {
		p.nextToken()
		graphClause := p.tryParseGQLGraphClause()
		query := p.parseGQLExistsContent()
		rbrace := p.expect("}").Pos
		return &ast.ExistsGQLSubQuery{
			Exists:      exists,
			Rbrace:      rbrace,
			Hint:        hint,
			GraphClause: graphClause,
			Query:       query,
		}
	}
	p.expect("(")
	query := p.parseQueryExpr()
	rparen := p.expect(")").Pos
	return &ast.ExistsSubQuery{
		Exists: exists,
		Rparen: rparen,
		Hint:   hint,
		Query:  query,
	}
}

func (p *Parser) parseGQLExistsContent() ast.GQLExistsContent {
	switch {
	case p.lookaheadGQLPathVariable():
		return p.parseGQLGraphPattern()
	case p.Token.IsKeywordLike("MATCH") || p.Token.IsKeywordLike("OPTIONAL"):
		// OPTIONAL MATCH or MATCH — if followed by more primitive statements / NEXT / RETURN chain,
		// treat as multi-linear; otherwise single match statement form.
		return p.parseGQLExistsMatchOrQuery()
	case p.Token.Kind == "@":
		// A leading traversal hint is invalid, but routing it through the graph-pattern
		// parser produces the specific leading-hint diagnostic instead of a generic
		// missing-query-statement error.
		return p.parseGQLGraphPattern()
	case p.Token.Kind == "(" || p.Token.Kind == "-" || p.Token.Kind == "<" || p.Token.Kind == "->",
		p.Token.Kind == "ALL" || p.Token.Kind == "ANY",
		p.Token.IsKeywordLike("SHORTEST") || p.Token.IsKeywordLike("CHEAPEST"),
		p.Token.IsKeywordLike("WALK") || p.Token.IsKeywordLike("TRAIL") ||
			p.Token.IsKeywordLike("SIMPLE") || p.Token.IsKeywordLike("ACYCLIC"):
		return p.parseGQLGraphPattern()
	default:
		return p.parseGQLMultiLinearQueryStatement()
	}
}

func (p *Parser) parseGQLExistsMatchOrQuery() ast.GQLExistsContent {
	// A MATCH can be either the standalone EXISTS form or the first statement of
	// a query. Reparse the latter through the normal query path to keep this
	// ambiguity handling separate from query parsing and recovery.
	lexer := p.cloneLexer()
	errorCount := len(p.errors)
	match := p.parseGQLMatch()
	if p.Token.Kind == "}" {
		return match
	}
	p.Lexer = lexer
	p.errors = p.errors[:errorCount]
	return p.parseGQLMultiLinearQueryStatement()
}

func (p *Parser) lookaheadGQLPathVariable() bool {
	if p.Token.Kind != token.TokenIdent {
		return false
	}

	lexer := p.cloneLexer()
	lexer.nextToken(false)
	return lexer.Token.Kind == "="
}

func (p *Parser) lookaheadValueGQLSubQuery() bool {
	lexer := p.cloneLexer()
	errorCount := len(p.errors)
	defer func() {
		p.Lexer = lexer
		p.errors = p.errors[:errorCount]
	}()
	if !p.Token.IsKeywordLike("VALUE") {
		return false
	}
	p.nextToken()
	p.tryParseHint()
	return p.Token.Kind == "{"
}

func (p *Parser) parseValueGQLSubQuery() *ast.ValueGQLSubQuery {
	value := p.expectKeywordLike("VALUE").Pos
	hint := p.tryParseHint()
	p.expect("{")
	graphClause := p.tryParseGQLGraphClause()
	query := p.parseGQLMultiLinearQueryStatement()
	rbrace := p.expect("}").Pos
	return &ast.ValueGQLSubQuery{
		Value:       value,
		Rbrace:      rbrace,
		Hint:        hint,
		GraphClause: graphClause,
		Query:       query,
	}
}

func (p *Parser) parseExtractExpr() *ast.ExtractExpr {
	extract := p.expect("EXTRACT").Pos
	p.expect("(")
	part := p.parseIdent()
	p.expect("FROM")
	e := p.parseExpr()
	atTimeZone := p.tryParseAtTimeZone()
	rparen := p.expect(")").Pos
	return &ast.ExtractExpr{
		Extract:    extract,
		Rparen:     rparen,
		Part:       part,
		Expr:       e,
		AtTimeZone: atTimeZone,
	}
}

func (p *Parser) tryParseAtTimeZone() *ast.AtTimeZone {
	if p.Token.Kind != "AT" {
		return nil
	}

	pos := p.expect("AT").Pos
	p.expectKeywordLike("TIME")
	p.expectKeywordLike("ZONE")
	e := p.parseExpr()
	return &ast.AtTimeZone{
		At:   pos,
		Expr: e,
	}
}

func (p *Parser) parseWithExprVar() *ast.WithExprVar {
	name := p.parseIdent()
	p.expect("AS")
	expr := p.parseExpr()

	return &ast.WithExprVar{
		Expr: expr,
		Name: name,
	}
}

func (p *Parser) lookaheadWithExprVar() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if p.Token.Kind != token.TokenIdent {
		return false
	}

	p.parseIdent()
	return p.Token.Kind == "AS"
}

func (p *Parser) parseWithExpr() *ast.WithExpr {
	with := p.expect("WITH").Pos
	p.expect("(")

	vars := []*ast.WithExprVar{p.parseWithExprVar()}
	p.expect(",")
	for p.lookaheadWithExprVar() {
		vars = append(vars, p.parseWithExprVar())
		p.expect(",")
	}

	expr := p.parseExpr()
	rparen := p.expect(")").Pos
	return &ast.WithExpr{
		With:   with,
		Rparen: rparen,
		Vars:   vars,
		Expr:   expr,
	}
}

func (p *Parser) parseParenExpr() ast.Expr {
	paren := p.Token

	if p.lookaheadSubQuery() {
		p.nextToken()
		query := p.parseQueryExpr()
		rparen := p.expect(")").Pos
		return &ast.ScalarSubQuery{
			Lparen: paren.Pos,
			Rparen: rparen,
			Query:  query,
		}
	}

	p.nextToken()
	expr := p.parseExpr()

	if p.Token.Kind == ")" {
		rparen := p.Token.Pos
		p.nextToken()
		return &ast.ParenExpr{
			Lparen: paren.Pos,
			Rparen: rparen,
			Expr:   expr,
		}
	}

	if p.Token.Kind != "," {
		p.panicfAtToken(&paren, "cannot parse (...) as expression, tuple struct literal or subquery")
	}

	p.expect(",")

	values := append([]ast.Expr{expr}, parseCommaSeparatedList(p, p.parseExpr)...)
	rparen := p.expect(")").Pos

	return &ast.TupleStructLiteral{
		Lparen: paren.Pos,
		Rparen: rparen,
		Values: values,
	}
}

func (p *Parser) parseArrayLiteralOrSubQuery() ast.Expr {
	pos := p.expect("ARRAY").Pos

	if p.Token.Kind == "{" {
		p.nextToken()
		graphClause := p.tryParseGQLGraphClause()
		query := p.parseGQLMultiLinearQueryStatement()
		rbrace := p.expect("}").Pos
		return &ast.ArrayGQLSubQuery{
			Array:       pos,
			Rbrace:      rbrace,
			GraphClause: graphClause,
			Query:       query,
		}
	}

	if p.Token.Kind == "(" {
		p.nextToken()
		query := p.parseQueryExpr()
		rparen := p.expect(")").Pos
		return &ast.ArraySubQuery{
			Array:  pos,
			Rparen: rparen,
			Query:  query,
		}
	}

	var t ast.Type
	if p.Token.Kind == "<" {
		p.nextToken()
		t = p.parseType()
		p.expect(">")
	}

	values, lbrack, rbrack := p.parseArrayLiteralBody()
	return &ast.ArrayLiteral{
		Array:  pos,
		Lbrack: lbrack,
		Rbrack: rbrack,
		Type:   t,
		Values: values,
	}
}

func (p *Parser) parseSimpleArrayLiteral() *ast.ArrayLiteral {
	values, lbrack, rbrack := p.parseArrayLiteralBody()
	return &ast.ArrayLiteral{
		Array:  token.InvalidPos,
		Lbrack: lbrack,
		Rbrack: rbrack,
		Values: values,
	}
}

func (p *Parser) parseArrayLiteralBody() (values []ast.Expr, lbrack, rbrack token.Pos) {
	lbrack = p.expect("[").Pos
	if p.Token.Kind != "]" {
		for p.Token.Kind != token.TokenEOF {
			values = append(values, p.parseExpr())
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
		}
	}
	rbrack = p.expect("]").Pos
	return
}

func (p *Parser) parseStructLiteral() ast.Expr {
	// Note that tuple struct syntax is handled in parseParenExpr.

	pos := p.expect("STRUCT").Pos
	if p.Token.Kind == "<" || p.Token.Kind == "<>" {
		return p.parseTypedStructLiteral(pos)
	}

	if p.Token.Kind != "(" {
		p.panicfAtToken(&p.Token, "expected token: <, <>, ( but: %s", p.Token.Kind)
	}

	return p.parseTypelessStructLiteral(pos)
}

func (p *Parser) parseTypedStructLiteral(pos token.Pos) *ast.TypedStructLiteral {
	fields, _ := p.parseStructTypeFields()

	p.expect("(")
	var values []ast.Expr
	if p.Token.Kind != ")" {
		values = parseCommaSeparatedList(p, p.parseExpr)
	}
	rparen := p.expect(")").Pos

	return &ast.TypedStructLiteral{
		Struct: pos,
		Rparen: rparen,
		Fields: fields,
		Values: values,
	}
}

func (p *Parser) parseTypelessStructLiteral(pos token.Pos) *ast.TypelessStructLiteral {
	p.expect("(")
	var values []ast.TypelessStructLiteralArg
	if p.Token.Kind != ")" {
		values = parseCommaSeparatedList(p, p.parseTypelessStructLiteralArg)
	}
	rparen := p.expect(")").Pos

	return &ast.TypelessStructLiteral{
		Struct: pos,
		Rparen: rparen,
		Values: values,
	}
}

func (p *Parser) parseTypelessStructLiteralArg() ast.TypelessStructLiteralArg {
	e := p.parseExpr()
	as := p.tryParseAsAlias(withRequiredAs)
	if as != nil {
		return &ast.Alias{
			Expr: e,
			As:   as,
		}
	}
	return &ast.ExprArg{
		Expr: e,
	}
}

func (p *Parser) parseDateLiteral(id token.Token) *ast.DateLiteral {
	s := p.parseStringLiteral()
	return &ast.DateLiteral{
		Date:  id.Pos,
		Value: s,
	}
}

func (p *Parser) parseTimestampLiteral(id token.Token) *ast.TimestampLiteral {
	s := p.parseStringLiteral()
	return &ast.TimestampLiteral{
		Timestamp: id.Pos,
		Value:     s,
	}
}

func (p *Parser) parseNumericLiteral(id token.Token) *ast.NumericLiteral {
	s := p.parseStringLiteral()
	return &ast.NumericLiteral{
		Numeric: id.Pos,
		Value:   s,
	}
}

func (p *Parser) parseJSONLiteral(id token.Token) *ast.JSONLiteral {
	s := p.parseStringLiteral()
	return &ast.JSONLiteral{
		JSON:  id.Pos,
		Value: s,
	}
}

var validDateTimePartNames = []ast.DateTimePart{
	ast.DateTimePartYear,
	ast.DateTimePartMonth,
	ast.DateTimePartDay,
	ast.DateTimePartDayOfWeek,
	ast.DateTimePartDayOfYear,
	ast.DateTimePartQuarter,
	ast.DateTimePartHour,
	ast.DateTimePartMinute,
	ast.DateTimePartSecond,
	ast.DateTimePartMillisecond,
	ast.DateTimePartMicrosecond,
	ast.DateTimePartNanosecond,
	ast.DateTimePartWeek,
	ast.DateTimePartISOYear,
	ast.DateTimePartISOWeek,
	ast.DateTimePartDate,
	ast.DateTimePartDateTime,
	ast.DateTimePartTime,
}

func (p *Parser) parseDateTimePart() (part ast.DateTimePart, pos, end token.Pos) {
	// Note: This function will support WEEKDAY(weekday) when it is released in Spanner

	ident := p.parseIdent()

	for _, dateTimePart := range validDateTimePartNames {
		if char.EqualFold(ident.Name, string(dateTimePart)) {
			return dateTimePart, ident.Pos(), ident.End()
		}
	}

	panic(p.errorfAtPosition(ident.Pos(), ident.End(), "invalid date time part: %s", ident.Name))
}

func (p *Parser) parseIntervalLiteral() ast.Expr {
	interval := p.expect("INTERVAL").Pos
	expr := p.parseExpr()

	// string parameter is not supported, so ast.Param will be caught as ast.IntValue.
	switch e := expr.(type) {
	case ast.IntValue:
		unit, _, end := p.parseDateTimePart()

		return &ast.IntervalLiteralSingle{
			Interval:        interval,
			Value:           e,
			DateTimePart:    unit,
			DateTimePartEnd: end,
		}
	case *ast.StringLiteral:
		starting, _, _ := p.parseDateTimePart()

		p.expect("TO")
		ending, _, endingEnd := p.parseDateTimePart()

		return &ast.IntervalLiteralRange{
			Interval:              interval,
			Value:                 e,
			StartingDateTimePart:  starting,
			EndingDateTimePart:    ending,
			EndingDateTimePartEnd: endingEnd,
		}
	default:
		panic(p.errorfAtToken(&p.Token, `expect int64_expression or datetime_parts_string, but: %v`, p.Token.Kind))
	}
}

func (p *Parser) lookaheadSubQuery() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if p.Token.Kind != "(" {
		return false
	}

	p.nextToken()
	// SELECT and FROM can both start a query.
	if p.Token.Kind == "SELECT" || p.Token.Kind == "FROM" {
		return true
	}

	// Nested SELECT or FROM queries may also indicate a subquery.
	nest := 0
	for p.Token.Kind == "(" {
		nest++
		p.nextToken()
	}
	if nest == 0 || (p.Token.Kind != "SELECT" && p.Token.Kind != "FROM") {
		return false
	}

	// ((...(SELECT ...)...) UNION indicates subquery.
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind == "(" {
			nest++
		}
		if p.Token.Kind == ")" {
			nest--
		}

		if nest == 0 {
			break
		}
		p.nextToken()
	}
	if nest != 0 {
		return false
	}
	p.nextToken()
	switch p.Token.Kind {
	case "UNION", "INTERSECT", "EXCEPT", "ORDER", "LIMIT":
		return true
	}
	return false
}

// ================================================================================
//
// Type
//
// ================================================================================

func (p *Parser) parseNamedType() *ast.NamedType {
	path := p.parseIdentOrPath()
	return &ast.NamedType{Path: path}
}

func (p *Parser) parseType() (t ast.Type) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			t = p.handleParseTypeError(r, l)
		}
	}()

	switch p.Token.Kind {
	case token.TokenIdent, "INTERVAL":
		if !p.lookaheadSimpleType() {
			return p.parseNamedType()
		}
		return p.parseSimpleType()
	case "ARRAY":
		return p.parseArrayType()
	case "STRUCT":
		return p.parseStructType()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: <ident>, ARRAY, STRUCT, but: %s", p.Token.Kind))
}

var simpleTypes = []string{
	"BOOL",
	"INT64",
	"FLOAT32",
	"FLOAT64",
	"DATE",
	"TIMESTAMP",
	"NUMERIC",
	"STRING",
	"BYTES",
	"JSON",
	"TOKENLIST",
	"INTERVAL",
}

func (p *Parser) parseSimpleType() *ast.SimpleType {
	// Only INTERVAL is a keyword.
	if p.Token.Kind == "INTERVAL" {
		pos := p.expect("INTERVAL").Pos

		return &ast.SimpleType{
			NamePos: pos,
			Name:    ast.IntervalTypeName,
		}
	}

	id := p.expect(token.TokenIdent)
	for _, typeName := range simpleTypes {
		if id.IsIdent(typeName) {
			return &ast.SimpleType{
				NamePos: id.Pos,
				Name:    ast.ScalarTypeName(typeName),
			}
		}
	}

	panic(p.errorfAtToken(id, "expected identifier: %s, but: %s", strings.Join(simpleTypes, ", "), id.Raw))
}

func (p *Parser) parseArrayType() *ast.ArrayType {
	pos := p.expect("ARRAY").Pos
	p.expect("<")
	t := p.parseType()

	var gt token.Pos
	if p.Token.Kind == ">>" {
		p.Token.Kind = ">"
		p.Token.Raw = ">"
		gt = p.Token.Pos
		p.Token.Pos += 1
	} else {
		gt = p.expect(">").Pos
	}
	return &ast.ArrayType{
		Array: pos,
		Gt:    gt,
		Item:  t,
	}
}

func (p *Parser) parseStructType() *ast.StructType {
	pos := p.expect("STRUCT").Pos
	if p.Token.Kind != "<" && p.Token.Kind != "<>" {
		p.panicfAtToken(&p.Token, "expected token: <, <>, but: %s", p.Token.Kind)
	}
	fields, gt := p.parseStructTypeFields()
	return &ast.StructType{
		Struct: pos,
		Gt:     gt,
		Fields: fields,
	}
}

func (p *Parser) parseStructTypeFields() ([]*ast.StructField, token.Pos) {
	if p.Token.Kind == "<>" {
		gt := p.Token.Pos + 1
		p.nextToken()
		return nil, gt
	}

	var fields []*ast.StructField
	p.expect("<")
	if p.Token.Kind != ">" && p.Token.Kind != ">>" {
		fields = parseCommaSeparatedList(p, p.parseFieldType)
	}

	var gt token.Pos
	if p.Token.Kind == ">>" {
		p.Token.Kind = ">"
		p.Token.Raw = ">"
		gt = p.Token.Pos
		p.Token.Pos += 1
	} else {
		gt = p.expect(">").Pos
	}

	return fields, gt
}

func (p *Parser) parseNewConstructor(newPos token.Pos, namedType *ast.NamedType) *ast.NewConstructor {
	p.expect("(")

	// Args can be empty like `NEW pkg.TypeName ()`.
	var args []ast.NewConstructorArg
	if p.Token.Kind != ")" {
		args = parseCommaSeparatedList(p, p.parseNewConstructorArg)
	}

	rparen := p.expect(")").Pos
	return &ast.NewConstructor{
		New:    newPos,
		Type:   namedType,
		Args:   args,
		Rparen: rparen,
	}
}

func (p *Parser) parseNewConstructorArg() ast.NewConstructorArg {
	// Currently, this method's contents are the same as `parseTypelessStructLiteralArg`.
	// It exists as an individual method for future extensibility.

	e := p.parseExpr()
	as := p.tryParseAsAlias(withRequiredAs)
	if as != nil {
		return &ast.Alias{
			Expr: e,
			As:   as,
		}
	}
	return &ast.ExprArg{
		Expr: e,
	}
}

func (p *Parser) parseBracedNewConstructorField() *ast.BracedConstructorField {
	name := p.parseIdent()
	var fieldValue ast.BracedConstructorFieldValue
	switch p.Token.Kind {
	case ":":
		colon := p.expect(":").Pos
		expr := p.parseExpr()
		fieldValue = &ast.BracedConstructorFieldValueExpr{Colon: colon, Expr: expr}
	case "{":
		fieldValue = p.parseBracedConstructor()
	default:
		p.panicfAtToken(&p.Token, "expected token: {, :, but: %s", p.Token.Kind)
	}
	return &ast.BracedConstructorField{Name: name, Value: fieldValue}
}

func (p *Parser) parseBracedConstructor() *ast.BracedConstructor {
	lbrace := p.expect("{").Pos

	// Braced constructor permits empty.
	var fields []*ast.BracedConstructorField
	for p.Token.Kind != "}" {
		if p.Token.Kind != token.TokenIdent {
			p.panicfAtToken(&p.Token, "expect <ident>, but %v", p.Token.Kind)
		}
		fields = append(fields, p.parseBracedNewConstructorField())

		// It is an optional comma.
		if p.Token.Kind == "," {
			p.nextToken()
		}
	}

	rbrace := p.expect("}").Pos

	return &ast.BracedConstructor{
		Lbrace: lbrace,
		Rbrace: rbrace,
		Fields: fields,
	}
}

func (p *Parser) parseBracedNewConstructor(newPos token.Pos, namedType *ast.NamedType) *ast.BracedNewConstructor {
	body := p.parseBracedConstructor()
	return &ast.BracedNewConstructor{
		New:  newPos,
		Type: namedType,
		Body: body,
	}
}

func (p *Parser) parseNewConstructors() ast.Expr {
	newPos := p.expect("NEW").Pos
	namedType := p.parseNamedType()

	switch p.Token.Kind {
	case "(":
		return p.parseNewConstructor(newPos, namedType)
	case "{":
		return p.parseBracedNewConstructor(newPos, namedType)
	default:
		p.panicfAtToken(&p.Token, `expect '{' or '(', but %v`, p.Token.Kind)
	}
	return nil
}

func (p *Parser) parseFieldType() *ast.StructField {
	lexer := p.cloneLexer()
	// Try to parse as "x INT64" case.
	if p.Token.Kind == token.TokenIdent {
		ident := p.parseIdent()
		if p.lookaheadType() {
			t := p.parseType()
			return &ast.StructField{
				Ident: ident,
				Type:  t,
			}
		}
	}

	p.Lexer = lexer
	return &ast.StructField{
		Type: p.parseType(),
	}
}

func (p *Parser) lookaheadType() bool {
	return p.Token.Kind == token.TokenIdent || p.Token.Kind == "INTERVAL" || p.Token.Kind == "ARRAY" || p.Token.Kind == "STRUCT"
}

func (p *Parser) lookaheadSimpleType() bool {
	if p.Token.Kind == "INTERVAL" {
		return true
	}

	if p.Token.Kind != token.TokenIdent {
		return false
	}

	id := p.Token

	return slices.ContainsFunc(simpleTypes, id.IsIdent)
}

// ================================================================================
//
// DDL
//
// ================================================================================

func (p *Parser) parseDDL() (ddl ast.DDL) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			ddl = &ast.BadDDL{BadNode: p.handleParseStatementError(r, l)}
		}
	}()

	pos := p.Token.Pos
	switch {
	case p.Token.Kind == "CREATE":
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("SCHEMA"):
			return p.parseCreateSchema(pos, false)
		case p.Token.IsKeywordLike("DATABASE"):
			return p.parseCreateDatabase(pos)
		case p.Token.IsKeywordLike("LOCALITY"):
			return p.parseCreateLocalityGroup(pos)
		case p.Token.IsKeywordLike("PLACEMENT"):
			return p.parseCreatePlacement(pos)
		case p.Token.Kind == "PROTO":
			return p.parseCreateProtoBundle(pos)
		case p.Token.IsKeywordLike("TABLE"):
			return p.parseCreateTable(pos)
		case p.Token.IsKeywordLike("QUEUE"):
			return p.parseCreateQueue(pos)
		case p.Token.IsKeywordLike("SEQUENCE"):
			return p.parseCreateSequence(pos)
		case p.Token.IsKeywordLike("VIEW"):
			return p.parseCreateView(pos, false)
		case p.Token.IsKeywordLike("INDEX") || p.Token.IsKeywordLike("UNIQUE") || p.Token.IsKeywordLike("NULL_FILTERED"):
			return p.parseCreateIndex(pos)
		case p.Token.IsKeywordLike("VECTOR"):
			return p.parseCreateVectorIndex(pos)
		case p.Token.IsKeywordLike("SEARCH"):
			return p.parseCreateSearchIndex(pos)
		case p.Token.IsKeywordLike("ROLE"):
			return p.parseCreateRole(pos)
		case p.Token.IsKeywordLike("CHANGE"):
			return p.parseCreateChangeStream(pos)
		case p.Token.IsKeywordLike("MODEL"):
			return p.parseCreateModel(pos, false)
		case p.Token.IsKeywordLike("FUNCTION"):
			return p.parseCreateFunction(pos, false)
		case p.Token.Kind == "OR":
			p.expect("OR")
			p.expectKeywordLike("REPLACE")
			switch {
			case p.Token.IsKeywordLike("VIEW"):
				return p.parseCreateView(pos, true)
			case p.Token.IsKeywordLike("SCHEMA"):
				return p.parseCreateSchema(pos, true)
			case p.Token.IsKeywordLike("MODEL"):
				return p.parseCreateModel(pos, true)
			case p.Token.IsKeywordLike("PROPERTY"):
				return p.parseCreatePropertyGraph(pos, true)
			case p.Token.IsKeywordLike("FUNCTION"):
				return p.parseCreateFunction(pos, true)
			}
		case p.Token.IsKeywordLike("PROPERTY"):
			return p.parseCreatePropertyGraph(pos, false)
		}
		p.panicfAtToken(&p.Token, "expected pseudo keyword: DATABASE, TABLE, INDEX, UNIQUE, NULL_FILTERED, ROLE, CHANGE, OR but: %s", p.Token.AsString)
	case p.Token.IsKeywordLike("ALTER"):
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("TABLE"):
			return p.parseAlterTable(pos)
		case p.Token.IsKeywordLike("QUEUE"):
			return p.parseAlterQueue(pos)
		case p.Token.IsKeywordLike("DATABASE"):
			return p.parseAlterDatabase(pos)
		case p.Token.IsKeywordLike("LOCALITY"):
			return p.parseAlterLocalityGroup(pos)
		case p.Token.Kind == "PROTO":
			return p.parseAlterProtoBundle(pos)
		case p.Token.IsKeywordLike("INDEX"):
			return p.parseAlterIndex(pos)
		case p.Token.IsKeywordLike("SEARCH"):
			return p.parseAlterSearchIndex(pos)
		case p.Token.IsKeywordLike("SEQUENCE"):
			return p.parseAlterSequence(pos)
		case p.Token.IsKeywordLike("CHANGE"):
			return p.parseAlterChangeStream(pos)
		case p.Token.IsKeywordLike("STATISTICS"):
			return p.parseAlterStatistics(pos)
		case p.Token.IsKeywordLike("MODEL"):
			return p.parseAlterModel(pos)
		case p.Token.IsKeywordLike("VECTOR"):
			return p.parseAlterVectorIndex(pos)
		}
		p.panicfAtToken(&p.Token, "expected pseudo keyword: TABLE, CHANGE, but: %s", p.Token.AsString)
	case p.Token.IsKeywordLike("DROP"):
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("SCHEMA"):
			return p.parseDropSchema(pos)
		case p.Token.IsKeywordLike("LOCALITY"):
			return p.parseDropLocalityGroup(pos)
		case p.Token.IsKeywordLike("PLACEMENT"):
			return p.parseDropPlacement(pos)
		case p.Token.Kind == "PROTO":
			return p.parseDropProtoBundle(pos)
		case p.Token.IsKeywordLike("TABLE"):
			return p.parseDropTable(pos)
		case p.Token.IsKeywordLike("QUEUE"):
			return p.parseDropQueue(pos)
		case p.Token.IsKeywordLike("INDEX"):
			return p.parseDropIndex(pos)
		case p.Token.IsKeywordLike("SEARCH"):
			return p.parseDropSearchIndex(pos)
		case p.Token.IsKeywordLike("VECTOR"):
			return p.parseDropVectorIndex(pos)
		case p.Token.IsKeywordLike("SEQUENCE"):
			return p.parseDropSequence(pos)
		case p.Token.IsKeywordLike("VIEW"):
			return p.parseDropView(pos)
		case p.Token.IsKeywordLike("ROLE"):
			return p.parseDropRole(pos)
		case p.Token.IsKeywordLike("CHANGE"):
			return p.parseDropChangeStream(pos)
		case p.Token.IsKeywordLike("MODEL"):
			return p.parseDropModel(pos)
		case p.Token.IsKeywordLike("PROPERTY"):
			return p.parseDropPropertyGraph(pos)
		case p.Token.IsKeywordLike("FUNCTION"):
			return p.parseDropFunction(pos)
		}
		p.panicfAtToken(&p.Token, "expected pseudo keyword: TABLE, INDEX, ROLE, CHANGE, MODEL, but: %s", p.Token.AsString)
	case p.Token.IsKeywordLike("RENAME"):
		p.nextToken()
		return p.parseRenameTable(pos)
	case p.Token.IsKeywordLike("GRANT"):
		p.nextToken()
		return p.parseGrant(pos)
	case p.Token.IsKeywordLike("REVOKE"):
		p.nextToken()
		return p.parseRevoke(pos)
	case p.Token.IsKeywordLike("ANALYZE"):
		return p.parseAnalyze()
	}

	if p.Token.Kind != token.TokenIdent {
		panic(p.errorfAtToken(&p.Token, "expected token: CREATE, <ident>, but: %s", p.Token.Kind))
	}

	panic(p.errorfAtToken(&p.Token, "expected pseudo keyword: ALTER, DROP, but: %s", p.Token.AsString))
}

func (p *Parser) parseCreateSchema(pos token.Pos, orReplace bool) *ast.CreateSchema {
	p.expectKeywordLike("SCHEMA")
	ifNotExists := p.parseIfNotExists()
	name := p.parseIdent()
	return &ast.CreateSchema{
		Create:      pos,
		OrReplace:   orReplace,
		IfNotExists: ifNotExists,
		Name:        name,
	}
}

func (p *Parser) parseDropSchema(pos token.Pos) *ast.DropSchema {
	p.expectKeywordLike("SCHEMA")
	ifExists := p.parseIfExists()
	name := p.parseIdent()
	return &ast.DropSchema{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseCreateDatabase(pos token.Pos) *ast.CreateDatabase {
	p.expectKeywordLike("DATABASE")
	name := p.parseIdent()

	return &ast.CreateDatabase{
		Create: pos,
		Name:   name,
	}
}

func (p *Parser) parseAlterDatabase(pos token.Pos) *ast.AlterDatabase {
	p.expectKeywordLike("DATABASE")
	name := p.parseIdent()
	p.expect("SET")
	options := p.parseOptions()

	return &ast.AlterDatabase{
		Alter:   pos,
		Name:    name,
		Options: options,
	}
}

func (p *Parser) parseCreateLocalityGroup(pos token.Pos) *ast.CreateLocalityGroup {
	p.expectKeywordLike("LOCALITY")
	p.expect("GROUP")
	name := p.parseIdent()

	options := p.tryParseOptions()

	return &ast.CreateLocalityGroup{
		Create:  pos,
		Name:    name,
		Options: options,
	}
}

func (p *Parser) parseAlterLocalityGroup(pos token.Pos) *ast.AlterLocalityGroup {
	p.expectKeywordLike("LOCALITY")
	p.expect("GROUP")
	name := p.parseIdent()

	p.expect("SET")
	options := p.parseOptions()

	return &ast.AlterLocalityGroup{
		Alter:   pos,
		Name:    name,
		Options: options,
	}
}

func (p *Parser) parseDropLocalityGroup(pos token.Pos) *ast.DropLocalityGroup {
	p.expectKeywordLike("LOCALITY")
	p.expect("GROUP")
	name := p.parseIdent()

	return &ast.DropLocalityGroup{
		Drop: pos,
		Name: name,
	}
}

func (p *Parser) parseCreatePlacement(pos token.Pos) *ast.CreatePlacement {
	p.expectKeywordLike("PLACEMENT")
	name := p.parseIdent()
	options := p.parseOptions()

	return &ast.CreatePlacement{
		Create:  pos,
		Name:    name,
		Options: options,
	}
}

func (p *Parser) parseDropPlacement(pos token.Pos) *ast.DropPlacement {
	p.expectKeywordLike("PLACEMENT")
	name := p.parseIdent()

	return &ast.DropPlacement{
		Drop: pos,
		Name: name,
	}
}

func (p *Parser) parseProtoBundleTypes() *ast.ProtoBundleTypes {
	lparen := p.expect("(").Pos

	var types []*ast.NamedType
	if p.Token.Kind != ")" {
		for {
			types = append(types, p.parseNamedType())

			if p.Token.Kind != "," {
				break
			}
			p.nextToken()

			// case of trailing comma
			if p.Token.Kind == ")" {
				break
			}
		}
	}
	rparen := p.expect(")").Pos

	return &ast.ProtoBundleTypes{
		Lparen: lparen,
		Rparen: rparen,
		Types:  types,
	}
}

func (p *Parser) parseCreateProtoBundle(pos token.Pos) *ast.CreateProtoBundle {
	p.expect("PROTO")
	p.expectKeywordLike("BUNDLE")
	types := p.parseProtoBundleTypes()

	return &ast.CreateProtoBundle{
		Create: pos,
		Types:  types,
	}
}

func (p *Parser) parseAlterProtoBundle(pos token.Pos) *ast.AlterProtoBundle {
	p.expect("PROTO")
	bundle := p.expectKeywordLike("BUNDLE").Pos
	insert := p.tryParseAlterProtoBundleInsert()
	update := p.tryParseAlterProtoBundleUpdate()
	delete := p.tryParseAlterProtoBundleDelete()

	return &ast.AlterProtoBundle{
		Alter:  pos,
		Bundle: bundle,
		Insert: insert,
		Update: update,
		Delete: delete,
	}
}

func (p *Parser) tryParseAlterProtoBundleInsert() *ast.AlterProtoBundleInsert {
	if !p.Token.IsKeywordLike("INSERT") {
		return nil
	}

	pos := p.expectKeywordLike("INSERT").Pos
	types := p.parseProtoBundleTypes()

	return &ast.AlterProtoBundleInsert{
		Insert: pos,
		Types:  types,
	}
}

func (p *Parser) tryParseAlterProtoBundleUpdate() *ast.AlterProtoBundleUpdate {
	if !p.Token.IsKeywordLike("UPDATE") {
		return nil
	}

	pos := p.expectKeywordLike("UPDATE").Pos
	types := p.parseProtoBundleTypes()

	return &ast.AlterProtoBundleUpdate{
		Update: pos,
		Types:  types,
	}
}

func (p *Parser) tryParseAlterProtoBundleDelete() *ast.AlterProtoBundleDelete {
	if !p.Token.IsKeywordLike("DELETE") {
		return nil
	}

	pos := p.expectKeywordLike("DELETE").Pos
	types := p.parseProtoBundleTypes()

	return &ast.AlterProtoBundleDelete{
		Delete: pos,
		Types:  types,
	}
}

func (p *Parser) parseDropProtoBundle(pos token.Pos) *ast.DropProtoBundle {
	p.expect("PROTO")
	bundle := p.expectKeywordLike("BUNDLE").Pos

	return &ast.DropProtoBundle{
		Drop:   pos,
		Bundle: bundle,
	}
}
func (p *Parser) parseCreateTable(pos token.Pos) *ast.CreateTable {
	p.expectKeywordLike("TABLE")
	ifNotExists := p.parseIfNotExists()
	name := p.parsePath()

	// This loop allows parsing trailing comma intentionally.
	p.expect("(")
	var columns []*ast.ColumnDef
	var constraints []*ast.TableConstraint
	var synonyms []*ast.Synonym
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind == ")" {
			break
		}
		switch {
		case p.Token.IsKeywordLike("CONSTRAINT"):
			constraints = append(constraints, p.parseConstraint())
		case p.Token.IsKeywordLike("FOREIGN"):
			fk := p.parseForeignKey()
			constraints = append(constraints, &ast.TableConstraint{
				ConstraintPos: token.InvalidPos,
				Constraint:    fk,
			})
		case p.Token.IsKeywordLike("CHECK"):
			c := p.parseCheck()
			constraints = append(constraints, &ast.TableConstraint{
				ConstraintPos: token.InvalidPos,
				Constraint:    c,
			})
		case p.Token.IsKeywordLike("PRIMARY"):
			pk := p.parseTablePrimaryKey()
			constraints = append(constraints, &ast.TableConstraint{
				ConstraintPos: token.InvalidPos,
				Constraint:    pk,
			})
		case p.Token.IsKeywordLike("SYNONYM"):
			synonym := p.parseSynonym()
			synonyms = append(synonyms, synonym)
		default:
			columns = append(columns, p.parseColumnDef())
		}
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
	}
	rparen := p.expect(")").Pos

	// PRIMARY KEY clause is now optional
	var keys []*ast.IndexKey
	primaryKeyRparen := token.InvalidPos
	if p.Token.IsKeywordLike("PRIMARY") {
		// Keep the slice non-nil to distinguish PRIMARY KEY () from an omitted clause.
		keys = []*ast.IndexKey{}
		p.nextToken()
		p.expectKeywordLike("KEY")

		p.expect("(")
		for p.Token.Kind != token.TokenEOF {
			if p.Token.Kind == ")" {
				break
			}
			keys = append(keys, p.parseIndexKey())
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
		}
		primaryKeyRparen = p.expect(")").Pos
	}

	cluster := p.tryParseCluster()
	rdp := p.tryParseCreateRowDeletionPolicy()

	var options *ast.Options
	if p.Token.Kind == "," {
		p.nextToken()
		options = p.parseOptions()
	}

	return &ast.CreateTable{
		Create:            pos,
		Rparen:            rparen,
		PrimaryKeyRparen:  primaryKeyRparen,
		IfNotExists:       ifNotExists,
		Name:              name,
		Columns:           columns,
		TableConstraints:  constraints,
		Synonyms:          synonyms,
		PrimaryKeys:       keys,
		Cluster:           cluster,
		RowDeletionPolicy: rdp,
		Options:           options,
	}
}

func (p *Parser) parseCreateQueue(pos token.Pos) *ast.CreateQueue {
	p.expectKeywordLike("QUEUE")
	ifNotExists := p.parseIfNotExists()
	name := p.parsePath()

	p.expect("(")
	columns := []*ast.ColumnDef{p.parseColumnDef()}
	for p.Token.Kind == "," {
		p.nextToken()
		if p.Token.Kind == ")" {
			break // Allow the trailing comma emitted by GetDatabaseDdl.
		}
		columns = append(columns, p.parseColumnDef())
	}
	p.expect(")")

	p.expectKeywordLike("PRIMARY")
	p.expectKeywordLike("KEY")
	p.expect("(")
	keys := []*ast.IndexKey{}
	if p.Token.Kind != ")" {
		keys = parseCommaSeparatedList(p, p.parseIndexKey)
	}
	rparen := p.expect(")").Pos

	cluster := p.tryParseCluster()
	rdp := p.tryParseCreateRowDeletionPolicy()

	var options *ast.Options
	if p.Token.Kind == "," {
		p.nextToken()
		options = p.parseOptions()
	}

	return &ast.CreateQueue{
		Create:            pos,
		PrimaryKeyRparen:  rparen,
		IfNotExists:       ifNotExists,
		Name:              name,
		Columns:           columns,
		PrimaryKeys:       keys,
		Cluster:           cluster,
		RowDeletionPolicy: rdp,
		Options:           options,
	}
}

func (p *Parser) parseAlterQueue(pos token.Pos) *ast.AlterQueue {
	p.expectKeywordLike("QUEUE")
	name := p.parsePath()

	var alteration ast.QueueAlteration
	switch {
	case p.Token.IsKeywordLike("ADD"):
		add := p.expectKeywordLike("ADD").Pos

		alteration = &ast.AddRowDeletionPolicy{
			Add:               add,
			RowDeletionPolicy: p.parseRowDeletionPolicy(),
		}
	case p.Token.IsKeywordLike("DROP"):
		drop := p.expectKeywordLike("DROP").Pos
		p.expectKeywordLike("ROW")
		p.expectKeywordLike("DELETION")
		policy := p.expectKeywordLike("POLICY").Pos

		alteration = &ast.DropRowDeletionPolicy{
			Drop:   drop,
			Policy: policy,
		}
	case p.Token.IsKeywordLike("REPLACE"):
		replace := p.expectKeywordLike("REPLACE").Pos

		alteration = &ast.ReplaceRowDeletionPolicy{
			Replace:           replace,
			RowDeletionPolicy: p.parseRowDeletionPolicy(),
		}
	case p.Token.Kind == "SET":
		set := p.expect("SET").Pos
		switch {
		case p.Token.IsKeywordLike("OPTIONS"):
			alteration = &ast.QueueSetOptions{
				Set:     set,
				Options: p.parseOptions(),
			}
		case p.Token.Kind == "ON":
			onDelete, end := p.parseOnDeleteAction(false)

			alteration = &ast.SetOnDelete{
				Set:         set,
				OnDelete:    onDelete,
				OnDeleteEnd: end,
			}
		case p.Token.IsKeywordLike("INTERLEAVE"):
			p.nextToken()
			p.expect("IN")

			var enforced bool
			if p.Token.IsKeywordLike("PARENT") {
				p.nextToken()
				enforced = true
			}

			table := p.parsePath()
			onDelete, end := p.tryParseOnDeleteAction(false)

			alteration = &ast.SetInterleaveIn{
				Set:         set,
				TableName:   table,
				Enforced:    enforced,
				OnDelete:    onDelete,
				OnDeleteEnd: end,
			}
		default:
			p.panicfAtToken(&p.Token, "expected ON, OPTIONS or INTERLEAVE")
		}
	default:
		p.panicfAtToken(&p.Token, "expected ADD, DROP, REPLACE or SET")
	}

	return &ast.AlterQueue{
		Alter:           pos,
		Name:            name,
		QueueAlteration: alteration,
	}
}

func (p *Parser) parseDropQueue(pos token.Pos) *ast.DropQueue {
	p.expectKeywordLike("QUEUE")
	ifExists := p.parseIfExists()
	name := p.parsePath()

	return &ast.DropQueue{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parsePath() *ast.Path {
	path := p.parseIdentOrPath()
	return &ast.Path{Idents: path}
}

func (p *Parser) parseSequenceParams() []ast.SequenceParam {
	var params []ast.SequenceParam
	for {
		param := p.tryParseSequenceParam()
		if param == nil {
			return params
		}

		params = append(params, param)
	}
}

func (p *Parser) parseCreateSequence(pos token.Pos) *ast.CreateSequence {
	p.expectKeywordLike("SEQUENCE")
	ifNotExists := p.parseIfNotExists()
	name := p.parsePath()
	params := p.parseSequenceParams()
	options := p.tryParseOptions()

	return &ast.CreateSequence{
		Create:      pos,
		Name:        name,
		IfNotExists: ifNotExists,
		Params:      params,
		Options:     options,
	}
}

func (p *Parser) parseCreateView(pos token.Pos, orReplace bool) *ast.CreateView {
	p.expectKeywordLike("VIEW")

	name := p.parsePath()
	securityType := p.parseSqlSecurity()

	p.expect("AS")

	query := p.parseQueryExpr()

	return &ast.CreateView{
		Create:       pos,
		Name:         name,
		OrReplace:    orReplace,
		SecurityType: securityType,
		Query:        query,
	}
}

func (p *Parser) parseDropView(pos token.Pos) *ast.DropView {
	p.expectKeywordLike("VIEW")
	ifExists := p.parseIfExists()
	name := p.parsePath()

	return &ast.DropView{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseIdentityColumn() *ast.IdentityColumn {
	pos := p.expectKeywordLike("GENERATED").Pos
	p.expect("BY")
	p.expect("DEFAULT")
	p.expect("AS")
	identity := p.expectKeywordLike("IDENTITY").Pos

	var params []ast.SequenceParam
	rparen := token.InvalidPos
	if p.Token.Kind == "(" {
		p.nextToken()
		params = p.parseSequenceParams()
		rparen = p.expect(")").Pos
	}

	return &ast.IdentityColumn{
		Generated: pos,
		Identity:  identity,
		Rparen:    rparen,
		Params:    params,
	}
}

func (p *Parser) parseColumnDef() *ast.ColumnDef {
	name := p.parseIdent()
	t, notNull, null := p.parseTypeNotNull()

	var defaultSemantics ast.ColumnDefaultSemantics
	switch {
	case p.Token.Kind == "DEFAULT":
		defaultSemantics = p.parseColumnDefaultExpr()
	case p.Token.Kind == "AS":
		defaultSemantics = p.parseGeneratedColumnExpr()
	case p.Token.IsKeywordLike("GENERATED"):
		defaultSemantics = p.parseIdentityColumn()
	case p.Token.IsKeywordLike("AUTO_INCREMENT"):
		pos := p.expectKeywordLike("AUTO_INCREMENT").Pos
		defaultSemantics = &ast.AutoIncrement{AutoIncrement: pos}
	}

	var placementKey *ast.PlacementKey
	if p.Token.IsKeywordLike("PLACEMENT") {
		placement := p.expectKeywordLike("PLACEMENT").Pos
		key := p.expectKeywordLike("KEY").Pos
		placementKey = &ast.PlacementKey{Placement: placement, Key: key}
	}

	hiddenPos := token.InvalidPos
	if p.Token.IsKeywordLike("HIDDEN") {
		hiddenPos = p.expectKeywordLike("HIDDEN").Pos
	}

	key := token.InvalidPos
	if p.Token.IsKeywordLike("PRIMARY") {
		p.nextToken()
		key = p.expectKeywordLike("KEY").Pos
	}

	options := p.tryParseOptions()

	return &ast.ColumnDef{
		Null:             null,
		Key:              key,
		Name:             name,
		Type:             t,
		NotNull:          notNull,
		PrimaryKey:       !key.Invalid(),
		DefaultSemantics: defaultSemantics,
		Hidden:           hiddenPos,
		PlacementKey:     placementKey,
		Options:          options,
	}
}

func (p *Parser) parseConstraint() *ast.TableConstraint {
	pos := p.expectKeywordLike("CONSTRAINT").Pos
	name := p.parseIdent()
	var c ast.Constraint
	switch {
	case p.Token.IsKeywordLike("FOREIGN"):
		c = p.parseForeignKey()
	case p.Token.IsKeywordLike("CHECK"):
		c = p.parseCheck()
	default:
		panic(p.errorfAtToken(&p.Token, "unknown constraint %s", p.Token.AsString))
	}
	return &ast.TableConstraint{
		ConstraintPos: pos,
		Name:          name,
		Constraint:    c,
	}
}

func (p *Parser) parseTablePrimaryKey() *ast.TablePrimaryKey {
	pos := p.expectKeywordLike("PRIMARY").Pos
	p.expectKeywordLike("KEY")

	p.expect("(")
	var keys []*ast.IndexKey
	if p.Token.Kind != ")" {
		keys = parseCommaSeparatedList(p, p.parseIndexKey)
	}
	rparen := p.expect(")").Pos

	return &ast.TablePrimaryKey{
		Primary: pos,
		Rparen:  rparen,
		Columns: keys,
	}
}

func (p *Parser) parseForeignKey() *ast.ForeignKey {
	pos := p.expectKeywordLike("FOREIGN").Pos
	p.expectKeywordLike("KEY")

	p.expect("(")
	columns := parseCommaSeparatedList(p, p.parseIdent)
	p.expect(")")
	p.expectKeywordLike("REFERENCES")
	refTable := p.parsePath()

	p.expect("(")
	refColumns := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos

	onDelete, onDeleteEnd := p.tryParseOnDeleteAction(true)

	enforced := token.InvalidPos
	var enforcement ast.Enforcement
	switch {
	case p.Token.Kind == "NOT":
		p.nextToken()
		enforced = p.expectKeywordLike("ENFORCED").Pos

		enforcement = ast.NotEnforced
	case p.Token.IsKeywordLike("ENFORCED"):
		enforced = p.expectKeywordLike("ENFORCED").Pos

		enforcement = ast.Enforced
	}

	return &ast.ForeignKey{
		Foreign:          pos,
		Rparen:           rparen,
		OnDeleteEnd:      onDeleteEnd,
		Enforced:         enforced,
		Columns:          columns,
		ReferenceTable:   refTable,
		ReferenceColumns: refColumns,
		OnDelete:         onDelete,
		Enforcement:      enforcement,
	}
}

func (p *Parser) parseCheck() *ast.Check {
	pos := p.expectKeywordLike("CHECK").Pos
	p.expect("(")
	expr := p.parseExpr()
	rparen := p.expect(")").Pos
	return &ast.Check{
		Check:  pos,
		Rparen: rparen,
		Expr:   expr,
	}
}

func (p *Parser) parseSynonym() *ast.Synonym {
	pos := p.expectKeywordLike("SYNONYM").Pos
	p.expect("(")
	name := p.parseIdent()
	rparen := p.expect(")").Pos

	return &ast.Synonym{
		Synonym: pos,
		Rparen:  rparen,
		Name:    name,
	}
}

func (p *Parser) parseTypeNotNull() (t ast.SchemaType, notNull bool, null token.Pos) {
	t = p.parseSchemaType()

	null = token.InvalidPos
	if p.Token.Kind == "NOT" {
		p.expect("NOT")
		null = p.expect("NULL").Pos
		notNull = true
	}
	return
}

func (p *Parser) parseColumnDefaultExpr() *ast.ColumnDefaultExpr {
	def := p.expect("DEFAULT").Pos
	p.expect("(")
	expr := p.parseExpr()
	rparen := p.expect(")").Pos

	var onUpdate *ast.OnUpdate
	if p.Token.Kind == "ON" {
		onUpdate = p.parseOnUpdate()
	}

	return &ast.ColumnDefaultExpr{
		Default:  def,
		Rparen:   rparen,
		Expr:     expr,
		OnUpdate: onUpdate,
	}
}

func (p *Parser) parseOnUpdate() *ast.OnUpdate {
	on := p.expect("ON").Pos
	p.expectKeywordLike("UPDATE")
	p.expect("(")
	expr := p.parseExpr()
	rparen := p.expect(")").Pos

	return &ast.OnUpdate{
		On:     on,
		Rparen: rparen,
		Expr:   expr,
	}
}

func (p *Parser) parseGeneratedColumnExpr() *ast.GeneratedColumnExpr {
	pos := p.expect("AS").Pos
	p.expect("(")
	expr := p.parseExpr()
	rparen := p.expect(")").Pos

	stored := token.InvalidPos
	if p.Token.IsKeywordLike("STORED") {
		stored = p.expectKeywordLike("STORED").Pos
	}

	return &ast.GeneratedColumnExpr{
		As:     pos,
		Stored: stored,
		Rparen: rparen,
		Expr:   expr,
	}
}

func (p *Parser) parseIndexKey() *ast.IndexKey {
	name := p.parseIdent()
	dir, dirPos := p.tryParseDirection()

	return &ast.IndexKey{
		DirPos: dirPos,
		Lparen: token.InvalidPos,
		Rparen: token.InvalidPos,
		Name:   name,
		Dir:    dir,
	}
}

func (p *Parser) parseCreateIndexKey() *ast.IndexKey {
	if p.Token.Kind != "(" {
		return p.parseIndexKey()
	}

	lparen := p.expect("(").Pos
	expr := p.parseExpr()
	rparen := p.expect(")").Pos
	dir, dirPos := p.tryParseDirection()

	return &ast.IndexKey{
		DirPos: dirPos,
		Lparen: lparen,
		Rparen: rparen,
		Expr:   expr,
		Dir:    dir,
	}
}

func (p *Parser) tryParseCluster() *ast.Cluster {
	if p.Token.Kind != "," {
		return nil
	}
	lexer := p.cloneLexer()
	pos := p.expect(",").Pos
	if !p.Token.IsKeywordLike("INTERLEAVE") {
		p.Lexer = lexer
		return nil
	}
	p.nextToken()
	p.expect("IN")

	var enforced bool
	if p.Token.IsKeywordLike("PARENT") {
		p.nextToken()
		enforced = true
	}

	name := p.parsePath()

	onDelete, onDeleteEnd := p.tryParseOnDeleteAction(false)

	return &ast.Cluster{
		Comma:       pos,
		OnDeleteEnd: onDeleteEnd,
		TableName:   name,
		Enforced:    enforced,
		OnDelete:    onDelete,
	}
}

func (p *Parser) tryParseCreateRowDeletionPolicy() *ast.CreateRowDeletionPolicy {
	if p.Token.Kind != "," {
		return nil
	}

	lexer := p.cloneLexer()
	pos := p.expect(",").Pos
	if !p.Token.IsKeywordLike("ROW") {
		p.Lexer = lexer
		return nil
	}

	rdp := p.parseRowDeletionPolicy()
	return &ast.CreateRowDeletionPolicy{
		Comma:             pos,
		RowDeletionPolicy: rdp,
	}
}

func (p *Parser) parseRowDeletionPolicy() *ast.RowDeletionPolicy {
	pos := p.expectKeywordLike("ROW").Pos
	p.expectKeywordLike("DELETION")
	p.expectKeywordLike("POLICY")
	p.expect("(")
	p.expectKeywordLike("OLDER_THAN")
	p.expect("(")
	timestampColumn := p.parseIdent()
	p.expect(",")
	p.expect("INTERVAL")
	numDays := p.parseIntLiteral()
	p.expectKeywordLike("DAY")
	p.expect(")")
	rparen := p.expect(")").Pos
	return &ast.RowDeletionPolicy{
		Row:        pos,
		ColumnName: timestampColumn,
		NumDays:    numDays,
		Rparen:     rparen,
	}
}

func (p *Parser) tryParseOnDeleteAction(allowSetNull bool) (onDelete ast.OnDeleteAction, onDeleteEnd token.Pos) {
	onDeleteEnd = token.InvalidPos
	if p.Token.Kind != "ON" {
		return
	}

	onDelete, onDeleteEnd = p.parseOnDeleteAction(allowSetNull)
	return
}

func (p *Parser) parseOnDeleteAction(allowSetNull bool) (onDelete ast.OnDeleteAction, onDeleteEnd token.Pos) {
	p.expect("ON")
	p.expectKeywordLike("DELETE")
	switch p.Token.Kind {
	case token.TokenIdent:
		onDeleteEnd = p.expectKeywordLike("CASCADE").End
		onDelete = ast.OnDeleteCascade
	case "NO":
		p.nextToken()
		onDeleteEnd = p.expectKeywordLike("ACTION").End
		onDelete = ast.OnDeleteNoAction
	case "SET":
		// SET NULL is a foreign-key action, not an interleaving action.
		if allowSetNull {
			p.nextToken()
			onDeleteEnd = p.expect("NULL").End
			onDelete = ast.OnDeleteSetNull
			break
		}
		fallthrough
	default:
		expected := "NO, <ident>"
		if allowSetNull {
			expected = "NO, SET, <ident>"
		}
		p.panicfAtToken(&p.Token, "expected token: %s, but: %s", expected, p.Token.Kind)
	}
	return
}

func (p *Parser) parseOptionsDef() *ast.OptionsDef {
	key := p.parseIdent()
	p.expect("=")
	value := p.parseExpr()
	return &ast.OptionsDef{
		Name:  key,
		Value: value,
	}
}

func (p *Parser) tryParseOptions() *ast.Options {
	if !p.Token.IsKeywordLike("OPTIONS") {
		return nil
	}
	return p.parseOptions()
}

func (p *Parser) parseOptions() *ast.Options {
	return p.parseOptionsWithEmptyRecords(false)
}

func (p *Parser) parseOptionsWithEmptyRecords(allowEmpty bool) *ast.Options {
	pos := p.expectKeywordLike("OPTIONS").Pos
	p.expect("(")
	var optionsDefs []*ast.OptionsDef
	if !allowEmpty || p.Token.Kind != ")" {
		optionsDefs = parseCommaSeparatedList(p, p.parseOptionsDef)
	}
	rparen := p.expect(")").Pos

	return &ast.Options{
		Options: pos,
		Rparen:  rparen,
		Records: optionsDefs,
	}
}

func (p *Parser) parseCreateVectorIndex(pos token.Pos) *ast.CreateVectorIndex {
	p.expectKeywordLike("VECTOR")
	p.expectKeywordLike("INDEX")
	ifNotExists := p.parseIfNotExists()
	name := p.parseIdent()
	p.expect("ON")
	tableName := p.parseIdent()
	p.expect("(")
	columnName := p.parseIdent()
	var extraKeyColumns []*ast.Ident
	if p.Token.Kind == "," {
		p.nextToken()
		extraKeyColumns = parseCommaSeparatedList(p, p.parseIdent)
	}
	p.expect(")")

	storing := p.tryParseStoring()
	where := p.tryParseWhere()
	options := p.parseOptions()

	return &ast.CreateVectorIndex{
		Create:          pos,
		IfNotExists:     ifNotExists,
		Name:            name,
		TableName:       tableName,
		ColumnName:      columnName,
		ExtraKeyColumns: extraKeyColumns,
		Storing:         storing,
		Where:           where,
		Options:         options,
	}
}

// INTERLEAVE can be a column name in either PARTITION BY or ORDER BY.
// Only ", INTERLEAVE IN" starts the clause.
func (p *Parser) lookaheadSearchIndexInterleave() bool {
	lexer := p.cloneLexer()
	lexer.nextToken(false)
	if !lexer.Token.IsKeywordLike("INTERLEAVE") {
		return false
	}

	lexer.nextToken(false)
	return lexer.Token.Kind == "IN"
}

func (p *Parser) tryParseSearchIndexOrderBy() *ast.OrderBy {
	if p.Token.Kind != "ORDER" {
		return nil
	}

	pos := p.expect("ORDER").Pos
	p.expect("BY")

	items := []*ast.OrderByItem{p.parseSearchIndexOrderByItem()}
	for p.Token.Kind == "," && !p.lookaheadSearchIndexInterleave() {
		p.nextToken()
		items = append(items, p.parseSearchIndexOrderByItem())
	}

	return &ast.OrderBy{
		Order: pos,
		Items: items,
	}
}

func (p *Parser) parseSearchIndexOrderByItem() *ast.OrderByItem {
	name := p.parseIdent()
	dir, dirPos := p.tryParseDirection()

	return &ast.OrderByItem{
		DirPos: dirPos,
		Expr:   name,
		Dir:    dir,
	}
}

func (p *Parser) parseCreateSearchIndex(pos token.Pos) *ast.CreateSearchIndex {
	p.expectKeywordLike("SEARCH")
	p.expectKeywordLike("INDEX")
	name := p.parsePath()

	p.expect("ON")
	tableName := p.parsePath()

	p.expect("(")
	columnName := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos

	storing := p.tryParseStoring()

	var partitionColumns []*ast.Ident
	if p.Token.Kind == "PARTITION" {
		p.nextToken()
		p.expect("BY")
		partitionColumns = []*ast.Ident{p.parseIdent()}
		for p.Token.Kind == "," && !p.lookaheadSearchIndexInterleave() {
			p.nextToken()
			partitionColumns = append(partitionColumns, p.parseIdent())
		}
	}

	orderBy := p.tryParseSearchIndexOrderBy()
	where := p.tryParseWhere()
	interleave := p.tryParseInterleaveIn()

	options := p.tryParseOptions()

	return &ast.CreateSearchIndex{
		Create:           pos,
		Name:             name,
		TableName:        tableName,
		TokenListPart:    columnName,
		Rparen:           rparen,
		Storing:          storing,
		PartitionColumns: partitionColumns,
		OrderBy:          orderBy,
		Where:            where,
		Interleave:       interleave,
		Options:          options,
	}
}

func (p *Parser) parseDropSearchIndex(pos token.Pos) *ast.DropSearchIndex {
	p.expectKeywordLike("SEARCH")
	p.expectKeywordLike("INDEX")
	ifExists := p.parseIfExists()
	name := p.parsePath()
	return &ast.DropSearchIndex{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}

}

func (p *Parser) parseAlterSearchIndex(pos token.Pos) *ast.AlterSearchIndex {
	p.expectKeywordLike("SEARCH")
	p.expectKeywordLike("INDEX")

	name := p.parsePath()
	alteration := p.parseIndexAlteration()

	return &ast.AlterSearchIndex{
		Alter:           pos,
		Name:            name,
		IndexAlteration: alteration,
	}
}

func (p *Parser) parseIndexAlteration() ast.IndexAlteration {
	switch {
	case p.Token.IsKeywordLike("ADD"):
		return p.parseAddStoredColumn()
	case p.Token.IsKeywordLike("DROP"):
		return p.parseDropStoredColumn()
	default:
		panic(p.errorfAtToken(&p.Token, "expected pseudo keyword: ADD, DROP, but: %s", p.Token.AsString))
	}
}

func (p *Parser) parseVectorIndexAlteration() ast.VectorIndexAlteration {
	switch {
	case p.Token.IsKeywordLike("ADD"):
		return p.parseAddStoredColumn()
	case p.Token.IsKeywordLike("DROP"):
		return p.parseDropStoredColumn()
	case p.Token.Kind == "SET":
		return p.parseVectorIndexSetOptions()
	case p.Token.IsKeywordLike("REBUILD"):
		rebuild := p.expectKeywordLike("REBUILD").Pos

		return &ast.VectorIndexRebuild{Rebuild: rebuild}
	default:
		panic(p.errorfAtToken(&p.Token, "expected token: SET, pseudo keyword: ADD, DROP, REBUILD, but: %s", p.Token.AsString))
	}
}

func (p *Parser) parseCreateIndex(pos token.Pos) *ast.CreateIndex {
	unique := false
	if p.Token.IsKeywordLike("UNIQUE") {
		p.nextToken()
		unique = true
	}

	nullFiltered := false
	if p.Token.IsKeywordLike("NULL_FILTERED") {
		p.nextToken()
		nullFiltered = true
	}

	p.expectKeywordLike("INDEX")

	ifNotExists := p.parseIfNotExists()

	name := p.parsePath()

	p.expect("ON")
	tableName := p.parsePath()

	p.expect("(")
	var keys []*ast.IndexKey
	for p.Token.Kind != token.TokenEOF {
		if p.Token.Kind == ")" {
			break
		}
		keys = append(keys, p.parseCreateIndexKey())
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
	}
	rparen := p.expect(")").Pos

	storing := p.tryParseStoring()
	where := p.tryParseWhere()
	interleaveIn := p.tryParseInterleaveIn()
	options := p.tryParseOptions()

	return &ast.CreateIndex{
		Create:       pos,
		Rparen:       rparen,
		Unique:       unique,
		NullFiltered: nullFiltered,
		IfNotExists:  ifNotExists,
		Name:         name,
		TableName:    tableName,
		Keys:         keys,
		Storing:      storing,
		Where:        where,
		InterleaveIn: interleaveIn,
		Options:      options,
	}
}

func (p *Parser) parseCreateChangeStream(pos token.Pos) *ast.CreateChangeStream {
	p.expectKeywordLike("CHANGE")
	p.expectKeywordLike("STREAM")
	ifNotExists := p.parseIfNotExists()
	name := p.parseIdent()
	cs := &ast.CreateChangeStream{
		Create:      pos,
		IfNotExists: ifNotExists,
		Name:        name,
	}
	if p.Token.Kind == "FOR" {
		cs.For = p.parseChangeStreamFor()
	}
	if p.Token.IsKeywordLike("OPTIONS") {
		cs.Options = p.parseOptions()
	}
	return cs

}

func (p *Parser) parseAlterChangeStream(pos token.Pos) *ast.AlterChangeStream {
	p.expectKeywordLike("CHANGE")
	p.expectKeywordLike("STREAM")
	name := p.parseIdent()
	cs := &ast.AlterChangeStream{
		Alter: pos,
		Name:  name,
	}
	if p.Token.Kind == "SET" {
		setpos := p.Token.Pos
		p.nextToken()
		if p.Token.Kind == "FOR" {
			cs.ChangeStreamAlteration = &ast.ChangeStreamSetFor{
				Set: setpos,
				For: p.parseChangeStreamFor(),
			}
			return cs
		} else if p.Token.IsKeywordLike("OPTIONS") {
			cs.ChangeStreamAlteration = &ast.ChangeStreamSetOptions{
				Set:     setpos,
				Options: p.parseOptions(),
			}
			return cs
		} else {
			p.panicfAtToken(&p.Token, "expected token: FOR, pseudo keyword: OPTIONS, but: %s", p.Token.Kind)
		}
	} else if p.Token.IsKeywordLike("DROP") {
		droppos := p.Token.Pos
		p.nextToken()
		p.expect("FOR")
		allpos := p.expect("ALL").Pos
		cs.ChangeStreamAlteration = &ast.ChangeStreamDropForAll{
			Drop: droppos,
			All:  allpos,
		}
		return cs
	} else {
		p.panicfAtToken(&p.Token, "expected SET FOR or DROP FOR ALL or SET OPTIONS")
	}
	return cs
}

func (p *Parser) parseDropChangeStream(pos token.Pos) *ast.DropChangeStream {
	p.expectKeywordLike("CHANGE")
	p.expectKeywordLike("STREAM")
	ifExists := p.parseIfExists()
	name := p.parseIdent()
	return &ast.DropChangeStream{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseFunctionParam() *ast.FunctionParam {
	name := p.parseIdent()
	t := p.parseFunctionDataType()

	var defaultExpr ast.Expr
	if p.Token.Kind == "DEFAULT" {
		p.nextToken()
		defaultExpr = p.parseExpr()
	}

	return &ast.FunctionParam{
		Name:        name,
		Type:        t,
		DefaultExpr: defaultExpr,
	}
}

func (p *Parser) parseCreateFunction(pos token.Pos, orReplace bool) *ast.CreateFunction {
	p.expectKeywordLike("FUNCTION")
	name := p.parsePath()

	p.expect("(")
	var params []*ast.FunctionParam
	if p.Token.Kind != ")" {
		params = parseCommaSeparatedList(p, p.parseFunctionParam)
	}
	p.expect(")")

	var returnType ast.SchemaType
	if p.Token.IsKeywordLike("RETURNS") {
		p.nextToken()
		returnType = p.parseFunctionDataType()
	}

	determinism := p.tryParseDeterminism()

	var language string
	if p.Token.IsKeywordLike("LANGUAGE") {
		p.nextToken()
		language = strings.ToUpper(p.parseIdent().Name)
	}

	var remote bool
	if p.Token.IsKeywordLike("REMOTE") {
		p.nextToken()
		remote = true
	}

	var sqlSecurity ast.SecurityType
	if p.Token.IsKeywordLike("SQL") {
		sqlSecurity = p.parseSqlSecurity()
	}

	var options *ast.Options
	var body ast.Expr
	asPos := token.InvalidPos
	rparenAsPos := token.InvalidPos
	if p.Token.Kind == "AS" {
		asPos = p.expect("AS").Pos
		p.expect("(")
		body = p.parseExpr()
		rparenAsPos = p.expect(")").Pos
	} else if p.Token.IsKeywordLike("OPTIONS") {
		options = p.parseOptions()
	} else {
		p.panicfAtToken(&p.Token, "expected AS or OPTIONS")
	}

	return &ast.CreateFunction{
		Create:      pos,
		OrReplace:   orReplace,
		Name:        name,
		Params:      params,
		ReturnType:  returnType,
		SqlSecurity: sqlSecurity,
		Determinism: determinism,
		Language:    language,
		Remote:      remote,
		Options:     options,
		Definition:  body,
		As:          asPos,
		RparenAs:    rparenAsPos,
	}
}

func (p *Parser) parseDropFunction(pos token.Pos) *ast.DropFunction {
	p.expectKeywordLike("FUNCTION")

	ifExists := p.parseIfExists()
	name := p.parsePath()

	return &ast.DropFunction{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) tryParseDeterminism() ast.Determinism {
	if p.Token.IsKeywordLike("DETERMINISTIC") {
		p.nextToken()
		return ast.DeterminismDeterministic
	}

	if p.Token.Kind == "NOT" {
		lexer := p.cloneLexer()
		p.nextToken()
		if p.Token.IsKeywordLike("DETERMINISTIC") {
			p.nextToken() // DETERMINISTIC
			return ast.DeterminismNotDeterministic
		}
		p.Lexer = lexer
	}

	return ""
}

func (p *Parser) parseSqlSecurity() ast.SecurityType {
	p.expectKeywordLike("SQL")
	p.expectKeywordLike("SECURITY")

	id := p.expect(token.TokenIdent)
	switch {
	case id.IsKeywordLike("INVOKER"):
		return ast.SecurityTypeInvoker
	case id.IsKeywordLike("DEFINER"):
		return ast.SecurityTypeDefiner
	default:
		p.panicfAtToken(id, "expected identifier: INVOKER, DEFINER, but: %s", id.Raw)
	}

	return ""
}

func (p *Parser) parseChangeStreamFor() ast.ChangeStreamFor {
	pos := p.expect("FOR").Pos
	if p.Token.Kind == "ALL" {
		all := p.expect("ALL").Pos
		return &ast.ChangeStreamForAll{
			For: pos,
			All: all,
		}

	}
	cswt := &ast.ChangeStreamForTables{
		For: pos,
	}
	for {
		tname := p.parseIdent()
		forTable := ast.ChangeStreamForTable{
			TableName: tname,
			Rparen:    token.InvalidPos,
		}

		if p.Token.Kind == "(" {
			p.nextToken()
			if p.Token.Kind != ")" {
				forTable.Columns = parseCommaSeparatedList(p, p.parseIdent)
			}
			forTable.Rparen = p.expect(")").Pos
		}

		cswt.Tables = append(cswt.Tables, &forTable)
		if p.Token.Kind == "," {
			p.nextToken()
			continue
		}
		break
	}
	return cswt

}

func (p *Parser) tryParseStoring() *ast.Storing {
	if !p.Token.IsKeywordLike("STORING") {
		return nil
	}
	pos := p.expectKeywordLike("STORING").Pos

	p.expect("(")
	columns := parseCommaSeparatedList(p, p.parseIdent)

	rparen := p.expect(")").Pos
	return &ast.Storing{
		Storing: pos,
		Rparen:  rparen,
		Columns: columns,
	}
}

func (p *Parser) tryParseInterleaveIn() *ast.InterleaveIn {
	if p.Token.Kind != "," {
		return nil
	}
	pos := p.expect(",").Pos
	p.expectKeywordLike("INTERLEAVE")
	p.expect("IN")
	name := p.parseIdent()

	return &ast.InterleaveIn{
		Comma:     pos,
		TableName: name,
	}
}

func (p *Parser) parseAlterTable(pos token.Pos) *ast.AlterTable {
	p.expectKeywordLike("TABLE")
	ifExists := p.parseIfExists()
	name := p.parsePath()

	var alteration ast.TableAlteration
	switch {
	case p.Token.IsKeywordLike("ADD"):
		alteration = p.parseAlterTableAdd()
	case p.Token.IsKeywordLike("DROP"):
		alteration = p.parseAlterTableDrop()
	case p.Token.IsKeywordLike("RENAME"):
		alteration = p.parseAlterTableRename()
	case p.Token.IsKeywordLike("REPLACE"):
		alteration = p.parseAlterTableReplace()
	case p.Token.Kind == "SET":
		alteration = p.parseAlterTableSet()
	case p.Token.IsKeywordLike("ALTER"):
		alteration = p.parseAlterColumn()
	default:
		if p.Token.Kind == token.TokenIdent {
			p.panicfAtToken(&p.Token, "expected pseuso keyword: ADD, ALTER, DROP, but: %s", p.Token.AsString)
		} else {
			p.panicfAtToken(&p.Token, "expected token: SET, <ident>, but: %s", p.Token.Kind)
		}
	}

	return &ast.AlterTable{
		Alter:           pos,
		IfExists:        ifExists,
		Name:            name,
		TableAlteration: alteration,
	}
}

func (p *Parser) parseAddSynonym(add token.Pos) *ast.AddSynonym {
	p.expectKeywordLike("SYNONYM")
	name := p.parseIdent()

	return &ast.AddSynonym{
		Add:  add,
		Name: name,
	}
}

func (p *Parser) parseAlterTableAdd() ast.TableAlteration {
	pos := p.expectKeywordLike("ADD").Pos

	var alteration ast.TableAlteration

	switch {
	case p.Token.IsKeywordLike("SYNONYM"):
		alteration = p.parseAddSynonym(pos)
	case p.Token.IsKeywordLike("COLUMN"):
		p.expectKeywordLike("COLUMN")
		ifNotExists := p.parseIfNotExists()
		column := p.parseColumnDef()
		alteration = &ast.AddColumn{
			Add:         pos,
			IfNotExists: ifNotExists,
			Column:      column,
		}
	case p.Token.IsKeywordLike("CONSTRAINT"):
		alteration = &ast.AddTableConstraint{
			Add:             pos,
			TableConstraint: p.parseConstraint(),
		}
	case p.Token.IsKeywordLike("FOREIGN"):
		fk := p.parseForeignKey()
		alteration = &ast.AddTableConstraint{
			Add: pos,
			TableConstraint: &ast.TableConstraint{
				ConstraintPos: token.InvalidPos,
				Constraint:    fk,
			},
		}
	case p.Token.IsKeywordLike("CHECK"):
		c := p.parseCheck()
		alteration = &ast.AddTableConstraint{
			Add: pos,
			TableConstraint: &ast.TableConstraint{
				ConstraintPos: token.InvalidPos,
				Constraint:    c,
			},
		}
	case p.Token.IsKeywordLike("ROW"):
		rdp := p.parseRowDeletionPolicy()

		alteration = &ast.AddRowDeletionPolicy{
			Add:               pos,
			RowDeletionPolicy: rdp,
		}
	default:
		p.panicfAtToken(&p.Token, "expected pseuso keyword: COLUMN, CONSTRAINT, FOREIGN, but: %s", p.Token.AsString)
	}

	return alteration
}

func (p *Parser) parseAlterTableDrop() ast.TableAlteration {
	pos := p.expectKeywordLike("DROP").Pos

	var alteration ast.TableAlteration

	switch {
	case p.Token.IsKeywordLike("SYNONYM"):
		p.expectKeywordLike("SYNONYM")
		name := p.parseIdent()
		alteration = &ast.DropSynonym{
			Drop: pos,
			Name: name,
		}
	case p.Token.IsKeywordLike("COLUMN"):
		p.expectKeywordLike("COLUMN")
		name := p.parseIdent()
		alteration = &ast.DropColumn{
			Drop: pos,
			Name: name,
		}
	case p.Token.IsKeywordLike("CONSTRAINT"):
		p.expectKeywordLike("CONSTRAINT")
		name := p.parseIdent()
		alteration = &ast.DropConstraint{
			Drop: pos,
			Name: name,
		}
	case p.Token.IsKeywordLike("ROW"):
		p.expectKeywordLike("ROW")
		p.expectKeywordLike("DELETION")
		policyPos := p.expectKeywordLike("POLICY").Pos
		alteration = &ast.DropRowDeletionPolicy{
			Drop:   pos,
			Policy: policyPos,
		}
	default:
		p.panicfAtToken(&p.Token, "expected pseuso keyword: COLUMN, CONSTRAINT, but: %s", p.Token.AsString)
	}

	return alteration
}

func (p *Parser) parseAlterTableRename() ast.TableAlteration {
	pos := p.expectKeywordLike("RENAME").Pos
	p.expect("TO")
	name := p.parseIdent()

	var addSynonym *ast.AddSynonym
	if p.Token.Kind == "," {
		p.nextToken()
		add := p.expectKeywordLike("ADD").Pos
		addSynonym = p.parseAddSynonym(add)
	}

	return &ast.RenameTo{
		Rename:     pos,
		Name:       name,
		AddSynonym: addSynonym,
	}
}

func (p *Parser) parseAlterTableReplace() ast.TableAlteration {
	pos := p.expectKeywordLike("REPLACE").Pos
	rdp := p.parseRowDeletionPolicy()

	return &ast.ReplaceRowDeletionPolicy{
		Replace:           pos,
		RowDeletionPolicy: rdp,
	}
}

func (p *Parser) parseAlterTableSet() ast.TableAlteration {
	pos := p.expect("SET").Pos
	switch {
	case p.Token.Kind == "ON":
		onDelete, onDeleteEnd := p.parseOnDeleteAction(false)

		return &ast.SetOnDelete{
			Set:         pos,
			OnDeleteEnd: onDeleteEnd,
			OnDelete:    onDelete,
		}
	case p.Token.IsKeywordLike("OPTIONS"):
		options := p.parseOptions()
		return &ast.AlterTableSetOptions{
			Set:     pos,
			Options: options,
		}
	case p.Token.IsKeywordLike("INTERLEAVE"):
		p.nextToken()
		p.expect("IN")

		var enforced bool
		if p.Token.IsKeywordLike("PARENT") {
			p.nextToken()
			enforced = true
		}

		tableName := p.parsePath()
		onDelete, onDeleteEnd := p.tryParseOnDeleteAction(false)

		return &ast.SetInterleaveIn{
			Set:         pos,
			Enforced:    enforced,
			TableName:   tableName,
			OnDeleteEnd: onDeleteEnd,
			OnDelete:    onDelete,
		}
	default:
		panic(p.errorfAtToken(&p.Token, "expected token: ON, OPTIONS, but: %s", p.Token.AsString))
	}
}

func (p *Parser) parseColumnAlteration() ast.ColumnAlteration {
	switch {
	case p.Token.Kind == "SET":
		set := p.expect("SET").Pos
		switch p.Token.Kind {
		case "DEFAULT":
			defaultExpr := p.parseColumnDefaultExpr()
			return &ast.AlterColumnSetDefault{
				Set:         set,
				DefaultExpr: defaultExpr,
			}
		case "ON":
			onUpdate := p.parseOnUpdate()
			return &ast.AlterColumnSetOnUpdate{
				Set:      set,
				OnUpdate: onUpdate,
			}
		default:
			options := p.parseOptions()
			return &ast.AlterColumnSetOptions{
				Set:     set,
				Options: options,
			}
		}
	case p.Token.IsKeywordLike("DROP"):
		drop := p.expectKeywordLike("DROP").Pos
		switch p.Token.Kind {
		case "ON":
			p.expect("ON")
			update := p.expectKeywordLike("UPDATE").Pos
			return &ast.AlterColumnDropOnUpdate{
				Drop:   drop,
				Update: update,
			}
		default:
			def := p.expect("DEFAULT").Pos
			return &ast.AlterColumnDropDefault{
				Drop:    drop,
				Default: def,
			}
		}
	case p.Token.IsKeywordLike("ALTER"):
		alter := p.expectKeywordLike("ALTER").Pos
		p.expectKeywordLike("IDENTITY")
		alteration := p.parseIdentityAlteration()
		return &ast.AlterColumnAlterIdentity{
			Alter:      alter,
			Alteration: alteration,
		}
	default:
		t, notNull, null := p.parseTypeNotNull()

		var defaultExpr *ast.ColumnDefaultExpr
		var generatedExpr *ast.GeneratedColumnExpr
		switch p.Token.Kind {
		case "DEFAULT":
			defaultExpr = p.parseColumnDefaultExpr()
		case "AS":
			generatedExpr = p.parseGeneratedColumnExpr()
		}
		return &ast.AlterColumnType{
			Type:          t,
			Null:          null,
			NotNull:       notNull,
			DefaultExpr:   defaultExpr,
			GeneratedExpr: generatedExpr,
		}
	}
}

func (p *Parser) parseSkipRange() *ast.SkipRange {
	pos := p.expectKeywordLike("SKIP").Pos
	p.expect("RANGE")
	min := p.parseIntLiteral()
	p.expect(",")
	max := p.parseIntLiteral()
	return &ast.SkipRange{
		Skip: pos,
		Min:  min,
		Max:  max,
	}
}

func (p *Parser) parseNoSkipRange() *ast.NoSkipRange {
	no := p.expect("NO").Pos
	p.expectKeywordLike("SKIP")
	rangePos := p.expect("RANGE").Pos

	return &ast.NoSkipRange{
		No:    no,
		Range: rangePos,
	}

}
func (p *Parser) parseIdentityAlteration() ast.IdentityAlteration {
	pos := p.Token.Pos

	switch {
	case p.Token.Kind == "SET":
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("SKIP"):
			skipRange := p.parseSkipRange()
			return &ast.SetSkipRange{
				Set:       pos,
				SkipRange: skipRange,
			}
		case p.Token.Kind == "NO":
			noSkipRange := p.parseNoSkipRange()
			return &ast.SetNoSkipRange{
				Set:         pos,
				NoSkipRange: noSkipRange,
			}
		default:
			panic(p.errorfAtToken(&p.Token, "expect SKIP or NO, but: %s", p.Token.AsString))
		}
	case p.Token.IsKeywordLike("RESTART"):
		return p.parseRestartCounterWith()
	default:
		panic(p.errorfAtToken(&p.Token, "expected token: SET, RESTART, but: %s", p.Token.AsString))
	}
}
func (p *Parser) parseAlterColumn() ast.TableAlteration {
	pos := p.expectKeywordLike("ALTER").Pos
	p.expectKeywordLike("COLUMN")

	name := p.parseIdent()

	alteration := p.parseColumnAlteration()
	return &ast.AlterColumn{
		Alter:      pos,
		Name:       name,
		Alteration: alteration,
	}
}

func (p *Parser) parseAlterIndex(pos token.Pos) *ast.AlterIndex {
	p.expectKeywordLike("INDEX")

	name := p.parsePath()
	alteration := p.parseIndexAlteration()

	return &ast.AlterIndex{
		Alter:           pos,
		Name:            name,
		IndexAlteration: alteration,
	}
}

func (p *Parser) parseRestartCounterWith() *ast.RestartCounterWith {
	restart := p.expectKeywordLike("RESTART").Pos
	p.expectKeywordLike("COUNTER")
	p.expect("WITH")

	counter := p.parseIntLiteral()

	return &ast.RestartCounterWith{
		Restart: restart,
		Counter: counter,
	}
}

func (p *Parser) tryParseSequenceParam() ast.SequenceParam {
	if !p.Token.IsKeywordLike("BIT_REVERSED_POSITIVE") && !p.Token.IsKeywordLike("SKIP") && !p.Token.IsKeywordLike("START") {
		return nil
	}

	return p.parseSequenceParam()
}

func (p *Parser) parseSequenceParam() ast.SequenceParam {
	pos := p.Token.Pos

	switch {
	case p.Token.IsKeywordLike("SKIP"):
		p.nextToken()
		p.expect("RANGE")

		min := p.parseIntLiteral()
		p.expect(",")
		max := p.parseIntLiteral()

		return &ast.SkipRange{
			Skip: pos,
			Min:  min,
			Max:  max,
		}
	case p.Token.IsKeywordLike("BIT_REVERSED_POSITIVE"):
		p.nextToken()

		return &ast.BitReversedPositive{BitReversedPositive: pos}
	case p.Token.IsKeywordLike("START"):
		p.nextToken()
		p.expectKeywordLike("COUNTER")
		p.expect("WITH")

		counter := p.parseIntLiteral()

		return &ast.StartCounterWith{
			Start:   pos,
			Counter: counter,
		}
	default:
		panic(p.errorfAtToken(&p.Token, `expect "BIT_REVERSED_POSITIVE", "SKIP", "START", but %q`, p.Token.AsString))
	}
}

func (p *Parser) parseAlterSequence(pos token.Pos) *ast.AlterSequence {
	p.expectKeywordLike("SEQUENCE")
	name := p.parsePath()

	var options *ast.Options
	if p.Token.Kind == "SET" {
		p.nextToken()
		options = p.parseOptions()
	}

	var skipRange *ast.SkipRange
	if p.Token.IsKeywordLike("SKIP") {
		skipRange = p.parseSkipRange()
	}

	var noSkipRange *ast.NoSkipRange
	if p.Token.Kind == "NO" {
		noSkipRange = p.parseNoSkipRange()
	}

	var restartCounterWith *ast.RestartCounterWith
	if p.Token.IsKeywordLike("RESTART") {
		restartCounterWith = p.parseRestartCounterWith()
	}

	return &ast.AlterSequence{
		Alter:              pos,
		Name:               name,
		Options:            options,
		RestartCounterWith: restartCounterWith,
		SkipRange:          skipRange,
		NoSkipRange:        noSkipRange,
	}
}

func (p *Parser) parseAddStoredColumn() *ast.AddStoredColumn {
	pos := p.expectKeywordLike("ADD").Pos
	p.expectKeywordLike("STORED")
	p.expectKeywordLike("COLUMN")

	name := p.parseIdent()

	return &ast.AddStoredColumn{
		Add:  pos,
		Name: name,
	}
}

func (p *Parser) parseDropStoredColumn() *ast.DropStoredColumn {
	pos := p.expectKeywordLike("DROP").Pos
	p.expectKeywordLike("STORED")
	p.expectKeywordLike("COLUMN")

	name := p.parseIdent()

	return &ast.DropStoredColumn{
		Drop: pos,
		Name: name,
	}
}

func (p *Parser) parseVectorIndexSetOptions() *ast.VectorIndexSetOptions {
	set := p.expect("SET").Pos
	options := p.parseOptions()
	return &ast.VectorIndexSetOptions{
		Set:     set,
		Options: options,
	}
}

func (p *Parser) parseDropTable(pos token.Pos) *ast.DropTable {
	p.expectKeywordLike("TABLE")
	ifExists := p.parseIfExists()
	name := p.parsePath()
	return &ast.DropTable{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseDropIndex(pos token.Pos) *ast.DropIndex {
	p.expectKeywordLike("INDEX")
	ifExists := p.parseIfExists()
	name := p.parsePath()
	return &ast.DropIndex{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseAlterVectorIndex(pos token.Pos) *ast.AlterVectorIndex {
	p.expectKeywordLike("VECTOR")
	p.expectKeywordLike("INDEX")
	name := p.parsePath()
	alteration := p.parseVectorIndexAlteration()
	return &ast.AlterVectorIndex{
		Alter:      pos,
		Name:       name,
		Alteration: alteration,
	}
}

func (p *Parser) parseDropVectorIndex(pos token.Pos) *ast.DropVectorIndex {
	p.expectKeywordLike("VECTOR")
	p.expectKeywordLike("INDEX")
	ifExists := p.parseIfExists()
	name := p.parseIdent()
	return &ast.DropVectorIndex{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseDropSequence(pos token.Pos) *ast.DropSequence {
	p.expectKeywordLike("SEQUENCE")
	ifExists := p.parseIfExists()
	name := p.parsePath()
	return &ast.DropSequence{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseCreateRole(pos token.Pos) *ast.CreateRole {
	p.expectKeywordLike("ROLE")
	name := p.parseIdent()
	return &ast.CreateRole{
		Create: pos,
		Name:   name,
	}

}

func (p *Parser) parseDropRole(pos token.Pos) *ast.DropRole {
	p.expectKeywordLike("ROLE")
	name := p.parseIdent()
	return &ast.DropRole{
		Drop: pos,
		Name: name,
	}

}

func (p *Parser) parseGrant(pos token.Pos) *ast.Grant {
	privilege := p.parsePrivilege()
	p.expect("TO")
	p.expectKeywordLike("ROLE")
	roles := parseCommaSeparatedList(p, p.parseIdent)
	return &ast.Grant{
		Grant:     pos,
		Privilege: privilege,
		Roles:     roles,
	}
}

func (p *Parser) parseRevoke(pos token.Pos) *ast.Revoke {
	privilege := p.parsePrivilege()
	p.expect("FROM")
	p.expectKeywordLike("ROLE")
	roles := parseCommaSeparatedList(p, p.parseIdent)
	return &ast.Revoke{
		Revoke:    pos,
		Privilege: privilege,
		Roles:     roles,
	}
}

func (p *Parser) parsePrivilege() ast.Privilege {
	if s := p.tryParseSelectPrivilegeOnAllViewsInSchema(); s != nil {
		return s
	}
	if s := p.tryParseSelectPrivilegeOnView(); s != nil {
		return s
	}
	if e := p.tryParseExecutePrivilegeOnTableFunction(); e != nil {
		return e
	}
	if u := p.tryParseUsagePrivilegeOnSchema(); u != nil {
		return u
	}
	if r := p.tryParseRolePrivilege(); r != nil {
		return r
	}
	if c := p.tryParseSelectPrivilegeOnAllChangeStreamsInSchema(); c != nil {
		return c
	}
	if c := p.tryParseSelectPrivilegeOnChangeStream(); c != nil {
		return c
	}
	if s := p.tryParsePrivilegeOnAllSequencesInSchema(); s != nil {
		return s
	}
	if s := p.tryParsePrivilegeOnSequence(); s != nil {
		return s
	}
	if t := p.tryParsePrivilegeOnAllTablesInSchema(); t != nil {
		return t
	}
	return p.parsePrivilegeOnTableOrQueue()
}

func (p *Parser) tryParseSelectPrivilegeOnAllViewsInSchema() *ast.SelectPrivilegeOnAllViewsInSchema {
	if p.Token.Kind != "SELECT" {
		return nil
	}
	lexer := p.cloneLexer()
	pos := p.expect("SELECT").Pos
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if p.Token.Kind != "ALL" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ALL")
	if !p.Token.IsKeywordLike("VIEWS") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("VIEWS")
	p.expect("IN")
	p.expectKeywordLike("SCHEMA")
	schemas := parseCommaSeparatedList(p, p.parsePath)
	return &ast.SelectPrivilegeOnAllViewsInSchema{
		Select:  pos,
		Schemas: schemas,
	}
}

func (p *Parser) tryParseSelectPrivilegeOnView() *ast.SelectPrivilegeOnView {
	if p.Token.Kind != "SELECT" {
		return nil
	}
	lexer := p.cloneLexer()
	pos := p.expect("SELECT").Pos
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if !p.Token.IsKeywordLike("VIEW") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("VIEW")
	names := parseCommaSeparatedList(p, p.parsePath)
	return &ast.SelectPrivilegeOnView{
		Select: pos,
		Names:  names,
	}
}

func (p *Parser) tryParseExecutePrivilegeOnTableFunction() *ast.ExecutePrivilegeOnTableFunction {
	if !p.Token.IsKeywordLike("EXECUTE") {
		return nil
	}
	pos := p.expectKeywordLike("EXECUTE").Pos
	p.expect("ON")
	p.expectKeywordLike("TABLE")
	p.expectKeywordLike("FUNCTION")
	names := parseCommaSeparatedList(p, p.parsePath)
	return &ast.ExecutePrivilegeOnTableFunction{
		Execute: pos,
		Names:   names,
	}
}

func (p *Parser) tryParseUsagePrivilegeOnSchema() *ast.UsagePrivilegeOnSchema {
	if !p.Token.IsKeywordLike("USAGE") {
		return nil
	}
	pos := p.expectKeywordLike("USAGE").Pos
	p.expect("ON")
	p.expectKeywordLike("SCHEMA")

	defaultPos := token.InvalidPos
	var schemas []*ast.Path
	if p.Token.Kind == "DEFAULT" {
		defaultPos = p.expect("DEFAULT").Pos
	} else {
		schemas = parseCommaSeparatedList(p, p.parsePath)
	}

	return &ast.UsagePrivilegeOnSchema{
		Usage:   pos,
		Default: defaultPos,
		Schemas: schemas,
	}
}

func (p *Parser) tryParseRolePrivilege() *ast.RolePrivilege {
	if !p.Token.IsKeywordLike("ROLE") {
		return nil
	}
	pos := p.expectKeywordLike("ROLE").Pos
	names := parseCommaSeparatedList(p, p.parseIdent)
	return &ast.RolePrivilege{
		Role:  pos,
		Names: names,
	}
}

func (p *Parser) tryParseSelectPrivilegeOnAllChangeStreamsInSchema() *ast.SelectPrivilegeOnAllChangeStreamsInSchema {
	if p.Token.Kind != "SELECT" {
		return nil
	}
	lexer := p.cloneLexer()
	pos := p.expect("SELECT").Pos
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if p.Token.Kind != "ALL" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ALL")
	if !p.Token.IsKeywordLike("CHANGE") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("CHANGE")
	p.expectKeywordLike("STREAMS")
	p.expect("IN")
	p.expectKeywordLike("SCHEMA")
	schemas := parseCommaSeparatedList(p, p.parsePath)

	return &ast.SelectPrivilegeOnAllChangeStreamsInSchema{
		Select:  pos,
		Schemas: schemas,
	}
}

func (p *Parser) tryParseSelectPrivilegeOnChangeStream() *ast.SelectPrivilegeOnChangeStream {
	if p.Token.Kind != "SELECT" {
		return nil
	}
	lexer := p.cloneLexer()
	pos := p.expect("SELECT").Pos
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if !p.Token.IsKeywordLike("CHANGE") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("CHANGE")
	p.expectKeywordLike("STREAM")
	names := parseCommaSeparatedList(p, p.parsePath)

	return &ast.SelectPrivilegeOnChangeStream{
		Select: pos,
		Names:  names,
	}
}

func (p *Parser) tryParsePrivilegeOnAllSequencesInSchema() *ast.PrivilegeOnAllSequencesInSchema {
	lexer := p.cloneLexer()
	privileges := parseCommaSeparatedList(p, p.parseSchemaTablePrivilege)
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if p.Token.Kind != "ALL" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ALL")
	if !p.Token.IsKeywordLike("SEQUENCES") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("SEQUENCES")
	p.requireSequencePrivileges(privileges)
	p.expect("IN")
	p.expectKeywordLike("SCHEMA")
	schemas := parseCommaSeparatedList(p, p.parsePath)
	return &ast.PrivilegeOnAllSequencesInSchema{
		Privileges: privileges,
		Schemas:    schemas,
	}
}

func (p *Parser) tryParsePrivilegeOnSequence() *ast.PrivilegeOnSequence {
	lexer := p.cloneLexer()
	privileges := parseCommaSeparatedList(p, p.parseSchemaTablePrivilege)
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if !p.Token.IsKeywordLike("SEQUENCE") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("SEQUENCE")
	p.requireSequencePrivileges(privileges)
	names := parseCommaSeparatedList(p, p.parsePath)
	return &ast.PrivilegeOnSequence{
		Privileges: privileges,
		Names:      names,
	}
}

func (p *Parser) requireSequencePrivileges(privileges []ast.TablePrivilege) {
	for _, privilege := range privileges {
		switch privilege.(type) {
		case *ast.SelectPrivilege, *ast.UpdatePrivilege:
			continue
		default:
			panic(p.errorfAtPosition(privilege.Pos(), privilege.End(), "expected sequence privilege: SELECT, UPDATE"))
		}
	}
}

func (p *Parser) tryParsePrivilegeOnAllTablesInSchema() *ast.PrivilegeOnAllTablesInSchema {
	lexer := p.cloneLexer()
	privileges := parseCommaSeparatedList(p, p.parseSchemaTablePrivilege)
	if p.Token.Kind != "ON" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ON")
	if p.Token.Kind != "ALL" {
		p.Lexer = lexer
		return nil
	}
	p.expect("ALL")
	if !p.Token.IsKeywordLike("TABLES") {
		p.Lexer = lexer
		return nil
	}
	p.expectKeywordLike("TABLES")
	p.expect("IN")
	p.expectKeywordLike("SCHEMA")
	schemas := parseCommaSeparatedList(p, p.parsePath)
	return &ast.PrivilegeOnAllTablesInSchema{
		Privileges: privileges,
		Schemas:    schemas,
	}
}

func (p *Parser) parsePrivilegeOnTableOrQueue() ast.Privilege {
	privileges := parseCommaSeparatedList(p, p.parseTablePrivilege)
	p.expect("ON")

	if p.Token.IsKeywordLike("QUEUE") {
		p.nextToken()
		names := parseCommaSeparatedList(p, p.parsePath)

		return &ast.PrivilegeOnQueue{
			Privileges: privileges,
			Names:      names,
		}
	}

	p.expectKeywordLike("TABLE")
	names := parseCommaSeparatedList(p, p.parsePath)

	return &ast.PrivilegeOnTable{
		Privileges: privileges,
		Names:      names,
	}
}

func (p *Parser) parseSchemaTablePrivilege() ast.TablePrivilege {
	pos := p.Token.Pos
	switch {
	case p.Token.Kind == "SELECT":
		p.nextToken()
		return &ast.SelectPrivilege{
			Select: pos,
			Rparen: token.InvalidPos,
		}
	case p.Token.IsKeywordLike("INSERT"):
		p.nextToken()
		return &ast.InsertPrivilege{
			Insert: pos,
			Rparen: token.InvalidPos,
		}
	case p.Token.IsKeywordLike("UPDATE"):
		p.nextToken()
		return &ast.UpdatePrivilege{
			Update: pos,
			Rparen: token.InvalidPos,
		}
	case p.Token.IsKeywordLike("DELETE"):
		p.nextToken()
		return &ast.DeletePrivilege{
			Delete: pos,
		}
	default:
		p.panicfAtToken(&p.Token, "expected privilege token: SELECT, INSERT, UPDATE, DELETE, but: %s", p.Token.AsString)
		return nil
	}
}

func (p *Parser) parseTablePrivilege() ast.TablePrivilege {
	pos := p.Token.Pos
	switch {
	case p.Token.Kind == "SELECT":
		p.nextToken()
		columns, rparen := p.tryParseTablePrivilegeColumns()
		return &ast.SelectPrivilege{
			Select:  pos,
			Rparen:  rparen,
			Columns: columns,
		}
	case p.Token.IsKeywordLike("INSERT"):
		p.nextToken()
		columns, rparen := p.tryParseTablePrivilegeColumns()
		return &ast.InsertPrivilege{
			Insert:  pos,
			Rparen:  rparen,
			Columns: columns,
		}
	case p.Token.IsKeywordLike("UPDATE"):
		p.nextToken()
		columns, rparen := p.tryParseTablePrivilegeColumns()
		return &ast.UpdatePrivilege{
			Update:  pos,
			Rparen:  rparen,
			Columns: columns,
		}
	case p.Token.IsKeywordLike("DELETE"):
		p.nextToken()
		return &ast.DeletePrivilege{
			Delete: pos,
		}
	}
	if p.Token.Kind != token.TokenIdent {
		panic(p.errorfAtToken(&p.Token, "expected pseudo keyword: INSERT, UPDATE, DELETE, but: %s", p.Token.AsString))
	} else {
		panic(p.errorfAtToken(&p.Token, "expected token: SELECT, <ident>, but: %s", p.Token.Kind))
	}
}

func (p *Parser) tryParseTablePrivilegeColumns() ([]*ast.Ident, token.Pos) {
	if p.Token.Kind != "(" {
		return nil, token.InvalidPos
	}
	p.nextToken()
	columns := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos
	return columns, rparen
}

// begin CREATE PROPERTY GRAPH

func (p *Parser) tryParsePropertyGraphOptions() *ast.Options {
	if !p.Token.IsKeywordLike("OPTIONS") {
		return nil
	}
	// Unlike other DDL options, property graph options can be empty.
	return p.parseOptionsWithEmptyRecords(true)
}

func (p *Parser) parseCreatePropertyGraph(pos token.Pos, orReplace bool) *ast.CreatePropertyGraph {
	p.expectKeywordLike("PROPERTY")
	p.expectKeywordLike("GRAPH")

	ifNotExists := p.parseIfNotExists()
	name := p.parseIdent()
	content := p.parsePropertyGraphContent()
	options := p.tryParsePropertyGraphOptions()

	return &ast.CreatePropertyGraph{
		Create:      pos,
		OrReplace:   orReplace,
		IfNotExists: ifNotExists,
		Name:        name,
		Content:     content,
		Options:     options,
	}
}

func (p *Parser) parsePropertyGraphContent() *ast.PropertyGraphContent {
	node := p.expectKeywordLike("NODE").Pos
	p.expectKeywordLike("TABLES")

	nodeTables := &ast.PropertyGraphNodeTables{
		Node:   node,
		Tables: p.parsePropertyGraphElementList(),
	}

	var edgeTables *ast.PropertyGraphEdgeTables
	if p.Token.IsKeywordLike("EDGE") {
		edge := p.expectKeywordLike("EDGE").Pos
		p.expectKeywordLike("TABLES")
		tables := p.parsePropertyGraphElementList()
		edgeTables = &ast.PropertyGraphEdgeTables{
			Edge:   edge,
			Tables: tables,
		}
	}

	return &ast.PropertyGraphContent{
		NodeTables: nodeTables,
		EdgeTables: edgeTables,
	}
}

func (p *Parser) parsePropertyGraphElementList() *ast.PropertyGraphElementList {
	lparen := p.expect("(").Pos
	elements := parseCommaSeparatedList(p, p.parsePropertyGraphElement)
	rparen := p.expect(")").Pos

	return &ast.PropertyGraphElementList{
		Lparen:   lparen,
		Rparen:   rparen,
		Elements: elements,
	}

}

func (p *Parser) parsePropertyGraphElement() *ast.PropertyGraphElement {
	name := p.parseIdent()

	var alias *ast.Ident
	if p.Token.Kind == "AS" {
		p.nextToken()
		alias = p.parseIdent()
	}

	keys := p.tryParsePropertyGraphElementKeys()
	properties := p.tryParsePropertyGraphLabelsOrProperties()
	dynamicLabel := p.tryParsePropertyGraphDynamicLabel()
	dynamicProperties := p.tryParsePropertyGraphDynamicProperties()

	return &ast.PropertyGraphElement{
		Name:              name,
		Alias:             alias,
		Keys:              keys,
		Properties:        properties,
		DynamicLabel:      dynamicLabel,
		DynamicProperties: dynamicProperties,
	}
}

// parsePropertyGraphLabelAndPropertiesList parses consecutive ast.PropertyGraphLabelAndProperties,
// and returns *ast.PropertyGraphLabelAndPropertiesList.
func (p *Parser) parsePropertyGraphLabelAndPropertiesList() *ast.PropertyGraphLabelAndPropertiesList {
	// list can be empty
	var list []*ast.PropertyGraphLabelAndProperties
	for p.Token.Kind == "DEFAULT" || p.Token.IsKeywordLike("LABEL") {
		elemLabel := p.parsePropertyGraphElementLabel()
		properties := p.tryParsePropertyGraphElementProperties()

		list = append(list, &ast.PropertyGraphLabelAndProperties{
			Label:      elemLabel,
			Properties: properties,
		})
	}

	return &ast.PropertyGraphLabelAndPropertiesList{
		LabelAndProperties: list,
	}
}

func (p *Parser) parsePropertyGraphElementLabel() ast.PropertyGraphElementLabel {
	if p.Token.Kind == "DEFAULT" {
		def := p.expect("DEFAULT").Pos
		label := p.expectKeywordLike("LABEL").Pos
		options := p.tryParsePropertyGraphOptions()

		return &ast.PropertyGraphElementLabelDefaultLabel{
			Default: def,
			Label:   label,
			Options: options,
		}
	}

	label := p.expectKeywordLike("LABEL").Pos
	name := p.parseIdent()

	return &ast.PropertyGraphElementLabelLabelName{
		Label: label,
		Name:  name,
	}
}

func (p *Parser) tryParsePropertyGraphElementProperties() ast.PropertyGraphElementProperties {
	if p.Token.Kind != "NO" && !p.Token.IsKeywordLike("PROPERTIES") {
		return nil
	}

	return p.parsePropertyGraphElementProperties()
}

func (p *Parser) parsePropertyGraphElementProperties() ast.PropertyGraphElementProperties {
	if p.Token.Kind != "NO" && !p.Token.IsKeywordLike("PROPERTIES") {
		p.panicfAtToken(&p.Token, `expect "NO" or "PROPERTIES", but %v`, p.Token.Kind)
	}

	if p.Token.Kind == "NO" {
		no := p.expect("NO").Pos
		properties := p.expectKeywordLike("PROPERTIES").Pos

		return &ast.PropertyGraphNoProperties{
			No:         no,
			Properties: properties,
		}
	}

	properties := p.expectKeywordLike("PROPERTIES")
	if p.Token.IsKeywordLike("ARE") || p.Token.Kind == "ALL" {
		// "ARE" is optional
		if p.Token.IsKeywordLike("ARE") {
			p.nextToken()
		}

		p.expect("ALL")
		columns := p.expectKeywordLike("COLUMNS").Pos

		var exceptColumns *ast.PropertyGraphColumnNameList
		if p.Token.Kind == "EXCEPT" {
			p.nextToken()
			exceptColumns = p.parsePropertyGraphColumnNameList()
		}

		return &ast.PropertyGraphPropertiesAre{
			Properties:    properties.Pos,
			Columns:       columns,
			ExceptColumns: exceptColumns,
		}
	}

	p.expect("(")
	list := parseCommaSeparatedList(p, p.parsePropertyGraphDerivedProperty)
	rparen := p.expect(")").Pos

	return &ast.PropertyGraphDerivedPropertyList{
		Rparen:            rparen,
		Properties:        properties.Pos,
		DerivedProperties: list,
	}
}

func (p *Parser) parsePropertyGraphDerivedProperty() *ast.PropertyGraphDerivedProperty {
	expr := p.parseExpr()

	var name *ast.Ident
	if p.Token.Kind == "AS" {
		p.nextToken()
		name = p.parseIdent()
	}

	return &ast.PropertyGraphDerivedProperty{
		Expr:    expr,
		Alias:   name,
		Options: p.tryParsePropertyGraphOptions(),
	}
}

func (p *Parser) tryParsePropertyGraphLabelsOrProperties() ast.PropertyGraphLabelsOrProperties {
	if p.Token.IsKeywordLike("LABEL") || p.Token.Kind == "DEFAULT" {
		return p.parsePropertyGraphLabelAndPropertiesList()
	}

	if properties := p.tryParsePropertyGraphElementProperties(); properties != nil {
		return &ast.PropertyGraphSingleProperties{
			Properties: properties,
		}
	}
	return nil
}

func (p *Parser) tryParsePropertyGraphElementKeys() ast.PropertyGraphElementKeys {
	if !p.Token.IsKeywordLike("KEY") && !p.Token.IsKeywordLike("SOURCE") {
		return nil
	}

	// element_key
	var elementKey *ast.PropertyGraphElementKey
	if p.Token.IsKeywordLike("KEY") {
		key := p.expectKeywordLike("KEY").Pos
		keyColumns := p.parsePropertyGraphColumnNameList()

		elementKey = &ast.PropertyGraphElementKey{
			Key:  key,
			Keys: keyColumns,
		}

		// if SOURCE KEY doesn't follow, it is node_element_key.
		if !p.Token.IsKeywordLike("SOURCE") {
			return &ast.PropertyGraphNodeElementKey{
				Key: elementKey,
			}
		}

	}

	// the rest of edge_element_keys

	// source_key
	source := p.expectKeywordLike("SOURCE").Pos
	p.expectKeywordLike("KEY")
	sourceColumns := p.parsePropertyGraphColumnNameList()
	p.expectKeywordLike("REFERENCES")
	sourceReference := p.parseIdent()
	sourceReferenceColumns := p.tryParsePropertyGraphColumnNameList()

	// destination_key
	destination := p.expectKeywordLike("DESTINATION").Pos
	p.expectKeywordLike("KEY")
	destinationColumns := p.parsePropertyGraphColumnNameList()
	p.expectKeywordLike("REFERENCES")
	destinationReference := p.parseIdent()
	destinationReferenceColumns := p.tryParsePropertyGraphColumnNameList()

	return &ast.PropertyGraphEdgeElementKeys{
		Element: elementKey,
		Source: &ast.PropertyGraphSourceKey{
			Source:           source,
			Keys:             sourceColumns,
			ElementReference: sourceReference,
			ReferenceColumns: sourceReferenceColumns,
		},
		Destination: &ast.PropertyGraphDestinationKey{
			Destination:      destination,
			Keys:             destinationColumns,
			ElementReference: destinationReference,
			ReferenceColumns: destinationReferenceColumns,
		},
	}
}

func (p *Parser) parsePropertyGraphColumnNameList() *ast.PropertyGraphColumnNameList {
	lparen := p.expect("(").Pos
	list := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos

	return &ast.PropertyGraphColumnNameList{
		Lparen:         lparen,
		Rparen:         rparen,
		ColumnNameList: list,
	}
}

func (p *Parser) tryParsePropertyGraphColumnNameList() *ast.PropertyGraphColumnNameList {
	if p.Token.Kind != "(" {
		return nil
	}
	return p.parsePropertyGraphColumnNameList()
}

func (p *Parser) lookaheadPropertyGraphDynamicLabel() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if !p.Token.IsKeywordLike("DYNAMIC") {
		return false
	}
	p.nextToken()

	return p.Token.IsKeywordLike("LABEL")
}

func (p *Parser) tryParsePropertyGraphDynamicLabel() *ast.PropertyGraphDynamicLabel {
	if !p.lookaheadPropertyGraphDynamicLabel() {
		return nil
	}

	dynamic := p.expectKeywordLike("DYNAMIC").Pos
	p.expectKeywordLike("LABEL")
	p.expect("(")
	name := p.parseIdent()
	rparen := p.expect(")").Pos

	return &ast.PropertyGraphDynamicLabel{
		Dynamic:    dynamic,
		Rparen:     rparen,
		ColumnName: name,
	}
}

func (p *Parser) lookaheadPropertyGraphDynamicProperties() bool {
	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	if !p.Token.IsKeywordLike("DYNAMIC") {
		return false
	}
	p.nextToken()

	return p.Token.IsKeywordLike("PROPERTIES")
}

func (p *Parser) tryParsePropertyGraphDynamicProperties() *ast.PropertyGraphDynamicProperties {
	if !p.lookaheadPropertyGraphDynamicProperties() {
		return nil
	}

	dynamic := p.expectKeywordLike("DYNAMIC").Pos
	p.expectKeywordLike("PROPERTIES")
	p.expect("(")
	name := p.parseIdent()
	rparen := p.expect(")").Pos

	return &ast.PropertyGraphDynamicProperties{
		Dynamic:    dynamic,
		Rparen:     rparen,
		ColumnName: name,
	}
}

// end CREATE PROPERTY GRAPH

func (p *Parser) parseDropPropertyGraph(pos token.Pos) *ast.DropPropertyGraph {
	p.expectKeywordLike("PROPERTY")
	p.expectKeywordLike("GRAPH")
	ifExists := p.parseIfExists()
	name := p.parseIdent()

	return &ast.DropPropertyGraph{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

func (p *Parser) parseSchemaType() ast.SchemaType {
	switch p.Token.Kind {
	case token.TokenIdent:
		return p.parseScalarSchemaType()
	case "ARRAY":
		pos := p.expect("ARRAY").Pos
		p.expect("<")
		t := p.parseScalarSchemaType()
		end := p.expect(">").Pos

		var namedArgs []*ast.NamedArg
		rparen := token.InvalidPos
		if p.Token.Kind == "(" {
			p.nextToken()
			namedArgs = parseCommaSeparatedList(p, p.parseNamedArg)
			rparen = p.expect(")").Pos
		}

		return &ast.ArraySchemaType{
			Array:     pos,
			Gt:        end,
			Item:      t,
			NamedArgs: namedArgs,
			Rparen:    rparen,
		}
	case "STRUCT":
		return p.parseStructType()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: ARRAY, <ident>, but: %s", p.Token.Kind))
}

func (p *Parser) parseAlterStatistics(pos token.Pos) *ast.AlterStatistics {
	p.expectKeywordLike("STATISTICS")
	name := p.parseIdent()
	p.expect("SET")
	options := p.parseOptions()

	return &ast.AlterStatistics{
		Alter:   pos,
		Name:    name,
		Options: options,
	}
}

func (p *Parser) parseAnalyze() *ast.Analyze {
	pos := p.expectKeywordLike("ANALYZE").Pos

	return &ast.Analyze{
		Analyze: pos,
	}
}

func (p *Parser) tryParseCreateModelColumn() *ast.CreateModelColumn {
	name := p.parseIdent()
	dataType := p.parseSchemaType()
	options := p.tryParseOptions()

	return &ast.CreateModelColumn{
		Name:     name,
		DataType: dataType,
		Options:  options,
	}
}

func (p *Parser) parseModelColumns(keyword string) (token.Pos, token.Pos, []*ast.CreateModelColumn) {
	keywordPos := p.expectKeywordLike(keyword).Pos
	p.expect("(")
	columns := []*ast.CreateModelColumn{p.tryParseCreateModelColumn()}

	for p.Token.Kind == "," {
		p.nextToken()
		if p.Token.Kind == ")" {
			break // allow trailing comma
		}
		columns = append(columns, p.tryParseCreateModelColumn())
	}

	rparen := p.expect(")").Pos

	return keywordPos, rparen, columns
}

func (p *Parser) tryParseCreateModelInputOutput() *ast.CreateModelInputOutput {
	if !p.Token.IsKeywordLike("INPUT") {
		return nil
	}

	pos, _, inputColumns := p.parseModelColumns("INPUT")
	_, rparen, outputColumns := p.parseModelColumns("OUTPUT")

	return &ast.CreateModelInputOutput{
		Input:         pos,
		Rparen:        rparen,
		InputColumns:  inputColumns,
		OutputColumns: outputColumns,
	}
}

func (p *Parser) parseCreateModel(pos token.Pos, orReplace bool) *ast.CreateModel {
	p.expectKeywordLike("MODEL")
	ifNotExists := !orReplace && p.parseIfNotExists()
	name := p.parseIdent()
	inputOutput := p.tryParseCreateModelInputOutput()
	remote := p.expectKeywordLike("REMOTE").Pos
	options := p.tryParseOptions()

	return &ast.CreateModel{
		Create:      pos,
		OrReplace:   orReplace,
		IfNotExists: ifNotExists,
		Name:        name,
		InputOutput: inputOutput,
		Remote:      remote,
		Options:     options,
	}

}

func (p *Parser) parseAlterModel(pos token.Pos) *ast.AlterModel {
	p.expectKeywordLike("MODEL")
	ifExists := p.parseIfExists()
	name := p.parseIdent()
	p.expect("SET")
	options := p.parseOptions()

	return &ast.AlterModel{
		Alter:    pos,
		IfExists: ifExists,
		Name:     name,
		Options:  options,
	}
}

func (p *Parser) parseDropModel(pos token.Pos) *ast.DropModel {
	p.expectKeywordLike("MODEL")
	ifExists := p.parseIfExists()
	name := p.parseIdent()

	return &ast.DropModel{
		Drop:     pos,
		IfExists: ifExists,
		Name:     name,
	}
}

// Usually, you don't need to update scalarSchemaTypes because NamedType can handle types.
// It is maintained for compatibility.
var scalarSchemaTypes = []string{
	"BOOL",
	"INT64",
	"FLOAT32",
	"FLOAT64",
	"DATE",
	"TIMESTAMP",
	"NUMERIC",
	"JSON",
	"TOKENLIST",
}

var sizedSchemaTypes = []string{
	"STRING",
	"BYTES",
}

// parseScalarSchemaType parses a scalar type for column definition.
// - STRING and BYTES: Size specification is mandatory. Always parsed as SizedSchemaType.
// - Other types: Size specification is denied. Parsed as ScalarSchemaType or NamedType.
func (p *Parser) parseScalarSchemaType() ast.SchemaType {
	if !p.lookaheadSimpleType() {
		return p.parseNamedType()
	}

	id := p.expect(token.TokenIdent)
	pos := id.Pos

	for _, name := range scalarSchemaTypes {
		if id.IsIdent(name) {
			return &ast.ScalarSchemaType{
				NamePos: pos,
				Name:    ast.ScalarTypeName(name),
			}
		}
	}

	for _, name := range sizedSchemaTypes {
		if id.IsIdent(name) {
			p.expect("(")
			max := false
			var size ast.IntValue
			if p.Token.IsIdent("MAX") {
				p.nextToken()
				max = true
			} else {
				size = p.parseIntValue()
			}
			rparen := p.expect(")").Pos
			return &ast.SizedSchemaType{
				NamePos: pos,
				Rparen:  rparen,
				Name:    ast.ScalarTypeName(name),
				Max:     max,
				Size:    size,
			}
		}
	}

	panic(p.errorfAtToken(id, "expect ident: %s, %s, but: %s", strings.Join(scalarSchemaTypes, ", "), strings.Join(sizedSchemaTypes, ", "), id.AsString))
}

func (p *Parser) parseFunctionDataType() ast.SchemaType {
	switch p.Token.Kind {
	case token.TokenIdent, "INTERVAL":
		return p.parseScalarFunctionSchemaType()
	case "ARRAY":
		return p.parseArrayFunctionSchemaType()
	case "STRUCT":
		return p.parseStructType()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: ARRAY, STRUCT, INTERVAL, <ident>, but: %s", p.Token.Kind))
}

// parseScalarFunctionSchemaType parses a scalar type for function parameter or return type.
// - STRING and BYTES: Size specification is optional.
//   - If size is specified, parsed as SizedSchemaType.
//   - If size is omitted, parsed as ScalarSchemaType.
//
// - Other types: Size specification is denied. Parsed as ScalarSchemaType.
func (p *Parser) parseScalarFunctionSchemaType() ast.SchemaType {
	if !p.lookaheadSimpleType() {
		return p.parseNamedType()
	}

	if p.Token.Kind == "INTERVAL" {
		pos := p.expect("INTERVAL").Pos
		return &ast.ScalarSchemaType{
			NamePos: pos,
			Name:    ast.IntervalTypeName,
		}
	}

	id := p.expect(token.TokenIdent)
	pos := id.Pos

	for _, name := range scalarSchemaTypes {
		if id.IsIdent(name) {
			return &ast.ScalarSchemaType{
				NamePos: pos,
				Name:    ast.ScalarTypeName(name),
			}
		}
	}

	for _, name := range sizedSchemaTypes {
		if id.IsIdent(name) {
			if p.Token.Kind == "(" {
				p.nextToken()
				max := false
				var size ast.IntValue
				if p.Token.IsIdent("MAX") {
					p.nextToken()
					max = true
				} else {
					size = p.parseIntValue()
				}
				rparen := p.expect(")").Pos
				return &ast.SizedSchemaType{
					NamePos: pos,
					Rparen:  rparen,
					Name:    ast.ScalarTypeName(name),
					Max:     max,
					Size:    size,
				}
			} else {
				return &ast.ScalarSchemaType{
					NamePos: pos,
					Name:    ast.ScalarTypeName(name),
				}
			}
		}
	}

	panic(p.errorfAtToken(id, "expect ident: %s, %s, but: %s", strings.Join(scalarSchemaTypes, ", "), strings.Join(sizedSchemaTypes, ", "), id.AsString))
}

func (p *Parser) parseArrayFunctionSchemaType() *ast.ArraySchemaType {
	pos := p.expect("ARRAY").Pos
	p.expect("<")
	t := p.parseFunctionDataType()
	end := p.expect(">").Pos

	var namedArgs []*ast.NamedArg
	rparen := token.InvalidPos
	if p.Token.Kind == "(" {
		p.nextToken()
		namedArgs = parseCommaSeparatedList(p, p.parseNamedArg)
		rparen = p.expect(")").Pos
	}

	return &ast.ArraySchemaType{
		Array:     pos,
		Gt:        end,
		Item:      t,
		NamedArgs: namedArgs,
		Rparen:    rparen,
	}
}

func (p *Parser) parseIfNotExists() bool {
	if p.Token.Kind == "IF" {
		p.nextToken()
		p.expect("NOT")
		p.expect("EXISTS")
		return true
	}
	return false
}

func (p *Parser) parseIfExists() bool {
	if p.Token.Kind == "IF" {
		p.nextToken()
		p.expect("EXISTS")
		return true
	}
	return false
}

// ================================================================================
//
// DML
//
// ================================================================================

// parseDML parses non-nested DML with optional hints.
// This function is parseStatements friendly.
func (p *Parser) parseDML() (dml ast.DML) {
	l := p.cloneLexer()
	defer func() {
		// Panic on tryParseHint()
		if r := recover(); r != nil {
			dml = &ast.BadDML{BadNode: p.handleParseStatementError(r, l)}
		}
	}()

	hint := p.tryParseHint()
	return p.parseDMLInternal(hint, false)
}

// parseDMLInternal can parse nested and non-nested DML with parsed hints.
// The behavior is controlled by nested flag.
// Note: It is recommended to use parseDML if you want to parse a complete DML statement.
func (p *Parser) parseDMLInternal(hint *ast.Hint, nested bool) (dml ast.DML) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			dml = &ast.BadDML{
				Hint:    hint,
				BadNode: p.handleParseStatementError(r, l),
			}
		}
	}()

	id := p.expect(token.TokenIdent)
	pos := id.Pos
	switch {
	case id.IsKeywordLike("INSERT"):
		return p.parseInsert(pos, hint, nested)
	case id.IsKeywordLike("DELETE"):
		return p.parseDelete(pos, hint)
	case id.IsKeywordLike("UPDATE"):
		return p.parseUpdate(pos, hint)
	}

	panic(p.errorfAtToken(id, "expect pseudo keyword: INSERT, DELETE,  UPDATE but: %s", id.AsString))
}

func (p *Parser) tryParseWithAction() *ast.WithAction {
	if p.Token.Kind != "WITH" {
		return nil
	}

	with := p.expect("WITH").Pos
	action := p.expectKeywordLike("ACTION").Pos
	alias := p.tryParseAsAlias(withRequiredAs)

	return &ast.WithAction{
		With:   with,
		Action: action,
		Alias:  alias,
	}
}

func (p *Parser) tryParseThenReturn() *ast.ThenReturn {
	if p.Token.Kind != "THEN" {
		return nil
	}

	then := p.expect("THEN").Pos
	p.expectKeywordLike("RETURN")
	withAction := p.tryParseWithAction()
	items := parseCommaSeparatedList(p, p.parseSelectItem)

	return &ast.ThenReturn{
		Then:       then,
		WithAction: withAction,
		Items:      items,
	}
}

func (p *Parser) parseInsert(pos token.Pos, hint *ast.Hint, nested bool) *ast.Insert {
	var insertOrType ast.InsertOrType
	or := token.InvalidPos
	if p.Token.Kind == "OR" {
		or = p.Token.Pos
		p.nextToken()
	}
	switch {
	case p.Token.IsKeywordLike("UPDATE"):
		insertOrType = ast.InsertOrTypeUpdate
	case p.Token.Kind == "IGNORE":
		insertOrType = ast.InsertOrTypeIgnore
	case !or.Invalid():
		p.panicfAtToken(&p.Token, "expected pseudo keyword: UPDATE, IGNORE, but: %s", p.Token.AsString)
	}
	if insertOrType != "" {
		p.nextToken()
	}

	if p.Token.Kind == "INTO" {
		p.nextToken()
	}

	name := p.parsePath()
	tableHint := p.tryParseHint()
	var as *ast.AsAlias
	if !p.Token.IsKeywordLike("VALUES") {
		as = p.tryParseAsAlias(withOptionalAs)
	}

	// Column list is optional only when nested update(not top-level DML).
	// Note: There is a ambiguity between column list and parenthesized query.
	var columns []*ast.Ident
	if !nested || (p.Token.Kind == "(" && !p.lookaheadSubQuery()) {
		p.expect("(")
		if p.Token.Kind != ")" {
			for p.Token.Kind != token.TokenEOF {
				columns = append(columns, p.parseIdent())
				if p.Token.Kind != "," {
					break
				}
				p.nextToken()
			}
		}
		p.expect(")")
	}

	var input ast.InsertInput
	if p.Token.IsKeywordLike("VALUES") {
		input = p.parseValuesInput()
	} else {
		input = p.parseSubQueryInput()
	}

	onConflict := p.tryParseOnConflict()
	assertRowsModified := p.tryParseAssertRowsModified()

	thenReturn := p.tryParseThenReturn()

	return &ast.Insert{
		Insert:             pos,
		Or:                 or,
		Hint:               hint,
		InsertOrType:       insertOrType,
		TableName:          name,
		TableHint:          tableHint,
		As:                 as,
		Columns:            columns,
		Input:              input,
		OnConflict:         onConflict,
		AssertRowsModified: assertRowsModified,
		ThenReturn:         thenReturn,
	}
}

func (p *Parser) parseValuesInput() *ast.ValuesInput {
	pos := p.expectKeywordLike("VALUES").Pos

	rows := parseCommaSeparatedList(p, p.parseValuesRow)

	return &ast.ValuesInput{
		Values: pos,
		Rows:   rows,
	}
}

func (p *Parser) parseValuesRow() *ast.ValuesRow {
	lparen := p.expect("(").Pos
	var exprs []*ast.DefaultExpr
	if p.Token.Kind != ")" {
		for p.Token.Kind != token.TokenEOF {
			exprs = append(exprs, p.parseDefaultExpr())
			if p.Token.Kind != "," {
				break
			}
			p.nextToken()
		}
	}
	rparen := p.expect(")").Pos

	return &ast.ValuesRow{
		Lparen: lparen,
		Rparen: rparen,
		Exprs:  exprs,
	}
}

func (p *Parser) parseDefaultExpr() *ast.DefaultExpr {
	if p.Token.Kind == "DEFAULT" {
		pos := p.expect("DEFAULT").Pos
		return &ast.DefaultExpr{
			DefaultPos: pos,
			Default:    true,
		}
	}

	expr := p.parseExpr()
	return &ast.DefaultExpr{
		DefaultPos: token.InvalidPos,
		Expr:       expr,
	}
}

func (p *Parser) parseSubQueryInput() *ast.SubQueryInput {
	query := p.parseQueryExpr()

	return &ast.SubQueryInput{
		Query: query,
	}
}

func (p *Parser) tryParseAssertRowsModified() *ast.AssertRowsModified {
	if p.Token.Kind != "ASSERT_ROWS_MODIFIED" {
		return nil
	}

	assert := p.expect("ASSERT_ROWS_MODIFIED").Pos
	numRows := p.parseExpr()

	return &ast.AssertRowsModified{
		Assert:  assert,
		NumRows: numRows,
	}
}

func (p *Parser) tryParseOnConflict() *ast.OnConflict {
	if p.Token.Kind != "ON" {
		return nil
	}

	on := p.expect("ON").Pos
	p.expectKeywordLike("CONFLICT")

	var conflictTarget ast.ConflictTarget
	switch p.Token.Kind {
	case "(":
		conflictTarget = p.parseConflictTargetColumns()
	case "ON":
		conflictTarget = p.parseConflictTargetOnConstraint()
	}

	var conflictAction ast.ConflictAction
	do := p.expectKeywordLike("DO").Pos
	switch {
	case p.Token.IsKeywordLike("NOTHING"):
		nothing := p.expectKeywordLike("NOTHING").Pos
		conflictAction = &ast.ConflictActionDoNothing{
			Do:      do,
			Nothing: nothing,
		}
	case p.Token.IsKeywordLike("UPDATE"):
		conflictAction = p.parseConflictActionDoUpdate(do)
	default:
		p.panicfAtToken(&p.Token, "expected pseudo keyword: NOTHING, UPDATE, but: %s", p.Token.AsString)
	}

	return &ast.OnConflict{
		On:             on,
		ConflictTarget: conflictTarget,
		ConflictAction: conflictAction,
	}
}

func (p *Parser) parseConflictTargetColumns() *ast.ConflictTargetColumns {
	lparen := p.expect("(").Pos
	columns := parseCommaSeparatedList(p, p.parseIdent)
	rparen := p.expect(")").Pos

	return &ast.ConflictTargetColumns{
		Lparen:  lparen,
		Rparen:  rparen,
		Columns: columns,
	}
}

func (p *Parser) parseConflictTargetOnConstraint() *ast.ConflictTargetOnConstraint {
	on := p.expect("ON").Pos
	p.expectKeywordLike("UNIQUE")
	p.expectKeywordLike("CONSTRAINT")
	name := p.parseIdent()

	return &ast.ConflictTargetOnConstraint{
		On:   on,
		Name: name,
	}
}

func (p *Parser) parseConflictActionDoUpdate(do token.Pos) *ast.ConflictActionDoUpdate {
	p.expectKeywordLike("UPDATE")
	p.expect("SET")

	updateItems := parseCommaSeparatedList(p, p.parseUpdateItem)

	var where *ast.Where
	if p.Token.Kind == "WHERE" {
		wherePos := p.expect("WHERE").Pos
		expr := p.parseExpr()
		where = &ast.Where{
			Where: wherePos,
			Expr:  expr,
		}
	}

	return &ast.ConflictActionDoUpdate{
		Do:          do,
		UpdateItems: updateItems,
		Where:       where,
	}
}

func (p *Parser) parseDelete(pos token.Pos, hint *ast.Hint) *ast.Delete {
	if p.Token.Kind == "FROM" {
		p.nextToken()
	}

	name := p.parsePath()
	tableHint := p.tryParseHint()
	as := p.tryParseAsAlias(withOptionalAs)
	where := p.parseWhere()
	assertRowsModified := p.tryParseAssertRowsModified()
	thenReturn := p.tryParseThenReturn()

	return &ast.Delete{
		Delete:             pos,
		Hint:               hint,
		TableName:          name,
		TableHint:          tableHint,
		As:                 as,
		Where:              where,
		AssertRowsModified: assertRowsModified,
		ThenReturn:         thenReturn,
	}
}

func (p *Parser) parseUpdate(pos token.Pos, hint *ast.Hint) *ast.Update {
	name := p.parsePath()
	tableHint := p.tryParseHint()
	as := p.tryParseAsAlias(withOptionalAs)

	p.expect("SET")

	items := parseCommaSeparatedList(p, p.parseUpdateItem)

	where := p.parseWhere()
	thenReturn := p.tryParseThenReturn()

	return &ast.Update{
		Update:     pos,
		Hint:       hint,
		TableName:  name,
		TableHint:  tableHint,
		As:         as,
		Updates:    items,
		Where:      where,
		ThenReturn: thenReturn,
	}
}

func (p *Parser) parseUpdateItem() ast.UpdateItem {
	if p.Token.Kind == "(" {
		lparen := p.expect("(").Pos
		dml := p.parseDMLInternal(nil, true)
		rparen := p.expect(")").Pos
		return &ast.UpdateItemDML{
			Lparen: lparen,
			Rparen: rparen,
			DML:    dml,
		}
	}

	path := p.parseIdentOrPath()
	p.expect("=")
	defaultExpr := p.parseDefaultExpr()

	return &ast.UpdateItemSetValue{
		Path:        path,
		DefaultExpr: defaultExpr,
	}
}

// ================================================================================
//
// Primitives
//
// ================================================================================

func (p *Parser) parseIdent() *ast.Ident {
	id := p.expect(token.TokenIdent)
	return &ast.Ident{
		NamePos: id.Pos,
		NameEnd: id.End,
		Name:    id.AsString,
	}
}

func (p *Parser) parseParam() *ast.Param {
	param := p.expect(token.TokenParam)
	return &ast.Param{
		Atmark: param.Pos,
		Name:   param.AsString,
	}
}

func (p *Parser) parseNullLiteral() *ast.NullLiteral {
	tok := p.expect("NULL")
	return &ast.NullLiteral{
		Null: tok.Pos,
	}
}

func (p *Parser) parseBoolLiteral() *ast.BoolLiteral {
	var value bool
	pos := p.Token.Pos
	switch p.Token.Kind {
	case "TRUE":
		value = true
	case "FALSE":
		value = false
	default:
		p.panicfAtToken(&p.Token, "expected token: TRUE, FALSE, but: %s", p.Token.Kind)
	}
	p.nextToken()
	return &ast.BoolLiteral{
		ValuePos: pos,
		Value:    value,
	}
}

func (p *Parser) parseIntLiteral() *ast.IntLiteral {
	i := p.expect(token.TokenInt)
	return &ast.IntLiteral{
		ValuePos: i.Pos,
		ValueEnd: i.End,
		Base:     i.Base,
		Value:    i.Raw,
	}
}

func (p *Parser) parseFloatLiteral() *ast.FloatLiteral {
	f := p.expect(token.TokenFloat)
	return &ast.FloatLiteral{
		ValuePos: f.Pos,
		ValueEnd: f.End,
		Value:    f.Raw,
	}
}

func (p *Parser) parseStringLiteral() *ast.StringLiteral {
	s := p.expect(token.TokenString)
	return &ast.StringLiteral{
		ValuePos: s.Pos,
		ValueEnd: s.End,
		Value:    s.AsString,
	}
}

func (p *Parser) parseBytesLiteral() *ast.BytesLiteral {
	b := p.expect(token.TokenBytes)
	return &ast.BytesLiteral{
		ValuePos: b.Pos,
		ValueEnd: b.End,
		Value:    []byte(b.AsString),
	}
}

func (p *Parser) parseIntValue() ast.IntValue {
	switch p.Token.Kind {
	case token.TokenParam:
		return p.parseParam()
	case token.TokenInt:
		return p.parseIntLiteral()
	case "CAST":
		return p.parseCastIntValue()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: <param>, <int>, CAST, but: %s", p.Token.Kind))
}

func (p *Parser) parseCastIntValue() *ast.CastIntValue {
	pos := p.expect("CAST").Pos
	p.expect("(")
	var v ast.IntValue
	switch p.Token.Kind {
	case token.TokenParam:
		v = p.parseParam()
	case token.TokenInt:
		v = p.parseIntLiteral()
	default:
		p.panicfAtToken(&p.Token, "expected token: <param>, <int>, but: %s", p.Token.Kind)
	}
	p.expect("AS")
	p.expectIdent("INT64")
	rparen := p.expect(")").Pos
	return &ast.CastIntValue{
		Cast:   pos,
		Rparen: rparen,
		Expr:   v,
	}
}

func (p *Parser) parseNumValue() ast.NumValue {
	switch p.Token.Kind {
	case token.TokenParam:
		return p.parseParam()
	case token.TokenInt:
		return p.parseIntLiteral()
	case token.TokenFloat:
		return p.parseFloatLiteral()
	case "CAST":
		return p.parseCastNumValue()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: <param>, <int>, <float>, CAST, but: %s", p.Token.Kind))
}

func (p *Parser) parseCastNumValue() *ast.CastNumValue {
	pos := p.expect("CAST").Pos
	p.expect("(")
	var v ast.NumValue
	switch p.Token.Kind {
	case token.TokenParam:
		v = p.parseParam()
	case token.TokenInt:
		v = p.parseIntLiteral()
	case token.TokenFloat:
		v = p.parseFloatLiteral()
	default:
		p.panicfAtToken(&p.Token, "expected token: <param>, <int>, <float>, but: %s", p.Token.Kind)
	}
	p.expect("AS")
	id := p.expect(token.TokenIdent)
	var t ast.ScalarTypeName
	switch {
	case id.IsIdent("INT64"):
		t = ast.Int64TypeName
	case id.IsIdent("FLOAT64"):
		t = ast.Float64TypeName
	default:
		p.panicfAtToken(id, "expected identifier: INT64, FLOAT64, but: %s", id.Raw)
	}
	rparen := p.expect(")").Pos
	return &ast.CastNumValue{
		Cast:   pos,
		Rparen: rparen,
		Expr:   v,
		Type:   t,
	}
}

func (p *Parser) parseStringValue() ast.StringValue {
	switch p.Token.Kind {
	case token.TokenParam:
		return p.parseParam()
	case token.TokenString:
		return p.parseStringLiteral()
	}

	panic(p.errorfAtToken(&p.Token, "expected token: <param>, <string>, but: %s", p.Token.Kind))
}

// ================================================================================
//
// Error Handlers
//
// ================================================================================

// collectError converts the accumulated parse errors into a single error and
// resets the error buffer so the Parser can be reused for a subsequent parse.
// It returns nil when no error has been accumulated.
func (p *Parser) collectError() error {
	if len(p.errors) == 0 {
		return nil
	}

	err := MultiError(p.errors)
	p.errors = nil
	return err
}

func (p *Parser) handleError(r any, l *Lexer) {
	e, ok := r.(*Error)
	if !ok {
		panic(r)
	}

	p.errors = append(p.errors, e)
	p.Lexer = l

	// When the panic escapes before the first token is read (a lexical error in
	// the very first token), the restored lexer still holds the zero token.
	// Advance once in noPanic mode so the recovery skip loops start from the
	// first real token instead of emitting a spurious empty token.
	if p.Token.Kind == "" {
		p.Lexer.nextToken(true)
	}
}

func (p *Parser) handleParseStatementError(r any, l *Lexer) *ast.BadNode {
	p.handleError(r, l)
	return p.consumeBadStatement()
}

// nextTokenAfterSemicolonRecover advances past a statement separator while
// keeping lexical errors inside the public multi-statement parse boundary.
func (p *Parser) nextTokenAfterSemicolonRecover() (bad *ast.BadNode) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			p.handleError(r, l)
			p.Lexer.nextToken(true)
			bad = p.consumeBadStatement()
		}
	}()

	p.nextToken()
	return nil
}

func (p *Parser) consumeBadStatement() *ast.BadNode {
	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
skip:
	for p.Token.Kind != token.TokenEOF {
		switch p.Token.Kind {
		case ";":
			break skip
		}
		end = p.Token.End
		tokens = append(tokens, p.Token.Clone())
		p.Lexer.nextToken(true)
	}

	return &ast.BadNode{
		NodePos: pos,
		NodeEnd: end,
		Tokens:  tokens,
	}
}

func (p *Parser) consumeBadGQLGraphPattern() *ast.BadNode {
	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
	for p.Token.Kind != token.TokenEOF {
		end = p.Token.End
		tokens = append(tokens, p.Token.Clone())
		p.Lexer.nextToken(true)
	}

	return &ast.BadNode{
		NodePos: pos,
		NodeEnd: end,
		Tokens:  tokens,
	}
}

func (p *Parser) handleParseQueryExprError(simple bool, r any, l *Lexer) *ast.BadQueryExpr {
	p.handleError(r, l)

	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
	nesting := 0
skip:
	for p.Token.Kind != token.TokenEOF {
		switch p.Token.Kind {
		case ";":
			break skip
		case "(":
			nesting += 1
		case ")":
			if nesting == 0 {
				break skip
			}
			nesting -= 1
		case "UNION", "INTERSECT", "EXCEPT":
			if simple && nesting == 0 {
				break skip
			}
		}
		end = p.Token.End
		tokens = append(tokens, p.Token.Clone())
		p.Lexer.nextToken(true)
	}

	return &ast.BadQueryExpr{
		BadNode: &ast.BadNode{
			NodePos: pos,
			NodeEnd: end,
			Tokens:  tokens,
		},
	}
}

func (p *Parser) handleParseExprError(r any, l *Lexer) *ast.BadExpr {
	p.handleError(r, l)

	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
	nesting := 0
skip:
	for p.Token.Kind != token.TokenEOF {
		switch p.Token.Kind {
		case ";":
			break skip
		case "(", "[", "{", "CASE", "WHEN":
			nesting += 1
		case ")", "]", "}", "END", "THEN":
			if nesting == 0 {
				break skip
			}
			nesting -= 1
		case ",", "AS", "FROM", "GROUP", "HAVING", "ORDER", "LIMIT", "AT", "UNION", "INTERSECT", "EXCEPT":
			if nesting == 0 {
				break skip
			}
		}
		end = p.Token.End
		tokens = append(tokens, p.Token.Clone())
		p.Lexer.nextToken(true)
	}

	return &ast.BadExpr{
		BadNode: &ast.BadNode{
			NodePos: pos,
			NodeEnd: end,
			Tokens:  tokens,
		},
	}
}

func (p *Parser) handleParseTypeError(r any, l *Lexer) *ast.BadType {
	p.handleError(r, l)

	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
	nesting := 0
skip:
	for p.Token.Kind != token.TokenEOF {
		switch p.Token.Kind {
		case ";":
			break skip
		case "<", "(":
			nesting += 1
		case ">", ")":
			if nesting == 0 {
				break skip
			}
			nesting -= 1
		case ">>":
			if nesting == 0 {
				break skip
			}
			if nesting == 1 {
				// The first ">" of ">>" closes this bad type, so consume it and
				// leave the second ">" for the enclosing type.
				gt := p.Token.Clone()
				gt.Kind = ">"
				gt.Raw = ">"
				gt.End = gt.Pos + 1
				tokens = append(tokens, gt)
				end = gt.End
				p.Token.Kind = ">"
				p.Token.Raw = ">"
				p.Token.Space = ""
				p.Token.Pos += 1
				break skip
			}
			nesting -= 2
		case ",":
			if nesting == 0 {
				break skip
			}
		}
		tokens = append(tokens, p.Token.Clone())
		end = p.Token.End
		p.Lexer.nextToken(true)
	}

	return &ast.BadType{
		BadNode: &ast.BadNode{
			NodePos: pos,
			NodeEnd: end,
			Tokens:  tokens,
		},
	}
}

// ================================================================================
//
// GQL
//
// ================================================================================

func (p *Parser) parseGQLQuery() *ast.GQLGraphQuery {
	hint := p.tryParseHint()
	return p.parseGQLQueryInternal(hint)
}

func (p *Parser) parseGQLQueryInternal(hint *ast.Hint) *ast.GQLGraphQuery {
	graphClause := p.parseGQLGraphClause()
	query := p.parseGQLMultiLinearQueryStatement()

	return &ast.GQLGraphQuery{
		Hint:        hint,
		GraphClause: graphClause,
		Query:       query,
	}
}

func (p *Parser) parseGQLGraphClause() *ast.GQLGraphClause {
	graphPos := p.expectKeywordLike("GRAPH").Pos
	graphName := p.parsePath()
	return &ast.GQLGraphClause{
		Graph:             graphPos,
		PropertyGraphName: graphName,
	}
}

func (p *Parser) tryParseGQLGraphClause() *ast.GQLGraphClause {
	if !p.Token.IsKeywordLike("GRAPH") {
		return nil
	}
	return p.parseGQLGraphClause()
}

func (p *Parser) parseGQLMultiLinearQueryStatement() *ast.GQLMultiLinearQueryStatement {
	return p.parseGQLMultiLinearQueryStatementWithRbraceRecovery(false)
}

func (p *Parser) parseGQLMultiLinearQueryStatementUntilRbrace() *ast.GQLMultiLinearQueryStatement {
	return p.parseGQLMultiLinearQueryStatementWithRbraceRecovery(true)
}

func (p *Parser) parseGQLMultiLinearQueryStatementWithRbraceRecovery(stopAtRbrace bool) *ast.GQLMultiLinearQueryStatement {
	var stmts []ast.GQLLinearQueryStatement
	stmts = append(stmts, p.parseGQLLinearQueryStatementWithRbraceRecovery(stopAtRbrace))

	for p.Token.IsKeywordLike("NEXT") {
		p.nextToken()
		stmts = append(stmts, p.parseGQLLinearQueryStatementWithRbraceRecovery(stopAtRbrace))
	}

	return &ast.GQLMultiLinearQueryStatement{
		Statements: stmts,
	}
}

func (p *Parser) parseGQLLinearQueryStatementWithRbraceRecovery(stopAtRbrace bool) (stmt ast.GQLLinearQueryStatement) {
	l := p.cloneLexer()
	defer func() {
		if r := recover(); r != nil {
			if !stopAtRbrace {
				stmt = &ast.BadGQLLinearQueryStatement{BadNode: p.handleParseStatementError(r, l)}
				return
			}
			p.handleError(r, l)
			stmt = &ast.BadGQLLinearQueryStatement{BadNode: p.consumeBadGQLLinearQueryStatementUntilRbrace()}
		}
	}()

	stmt = p.parseGQLSimpleLinearQueryStatement()
	for p.lookaheadSetOp() {
		op, opTok := p.parseSetOp()
		allOrDistinct := p.tryParseAllOrDistinct()
		right := p.parseGQLSimpleLinearQueryStatement()

		if c, ok := stmt.(*ast.GQLCompoundLinearQueryStatement); ok {
			if c.Op != op || c.AllOrDistinct != allOrDistinct {
				p.panicfAtToken(&opTok, "all set operator at the same level must be the same")
			}
			c.Statements = append(c.Statements, right)
		} else {
			stmt = &ast.GQLCompoundLinearQueryStatement{
				Op:            op,
				AllOrDistinct: allOrDistinct,
				Statements:    []ast.GQLLinearQueryStatement{stmt, right},
			}
		}
	}
	return stmt
}

func (p *Parser) consumeBadGQLLinearQueryStatementUntilRbrace() *ast.BadNode {
	var tokens []*token.Token
	pos := p.Token.Pos
	end := p.Token.Pos
	nesting := 0
skip:
	for p.Token.Kind != token.TokenEOF {
		switch p.Token.Kind {
		case "{":
			nesting++
		case "}":
			if nesting == 0 {
				break skip
			}
			nesting--
		}
		end = p.Token.End
		tokens = append(tokens, p.Token.Clone())
		p.Lexer.nextToken(true)
	}

	return &ast.BadNode{
		NodePos: pos,
		NodeEnd: end,
		Tokens:  tokens,
	}
}

func (p *Parser) parseGQLSimpleLinearQueryStatement() *ast.GQLSimpleLinearQueryStatement {
	var stmts []ast.GQLPrimitiveQueryStatement
	for {
		stmt := p.tryParseGQLPrimitiveQueryStatement()
		if stmt == nil {
			break
		}
		stmts = append(stmts, stmt)
		if _, ok := stmt.(*ast.GQLReturn); ok {
			break
		}
	}

	if len(stmts) == 0 {
		p.panicfAtToken(&p.Token, "expect one or more GQL statements, but: %v", p.Token.Kind)
	}

	if _, ok := stmts[len(stmts)-1].(*ast.GQLReturn); !ok {
		p.panicfAtToken(&p.Token, "linear query must end with RETURN")
	}

	return &ast.GQLSimpleLinearQueryStatement{
		Statements: stmts,
	}
}

func (p *Parser) tryParseGQLPrimitiveQueryStatement() ast.GQLPrimitiveQueryStatement {
	switch {
	case p.Token.IsKeywordLike("OPTIONAL"):
		lexer := p.cloneLexer()
		p.nextToken() // OPTIONAL
		if p.Token.IsKeywordLike("CALL") {
			p.Lexer = lexer
			return p.parseGQLCall()
		}
		p.Lexer = lexer
		return p.parseGQLMatch()
	case p.Token.IsKeywordLike("MATCH"):
		return p.parseGQLMatch()
	case p.Token.IsKeywordLike("CALL"):
		return p.parseGQLCall()
	case p.Token.IsKeywordLike("RETURN"):
		return p.parseGQLReturn()
	case p.Token.Kind == "WITH":
		return p.parseGQLWith()
	case p.Token.IsKeywordLike("FILTER"):
		return p.parseGQLFilter()
	case p.Token.Kind == "FOR":
		return p.parseGQLFor()
	case p.Token.IsKeywordLike("LET"):
		return p.parseGQLLet()
	case p.Token.Kind == "ORDER":
		return p.parseGQLOrderBy()
	case p.Token.Kind == "LIMIT":
		return p.parseGQLLimit()
	case p.Token.IsKeywordLike("OFFSET") || p.Token.IsKeywordLike("SKIP"):
		return p.parseGQLOffset()
	default:
		return nil
	}
}

func (p *Parser) parseGQLCall() ast.GQLPrimitiveQueryStatement {
	optional := token.InvalidPos
	if p.Token.IsKeywordLike("OPTIONAL") {
		optional = p.expectKeywordLike("OPTIONAL").Pos
	}
	call := p.expectKeywordLike("CALL").Pos

	per := token.InvalidPos
	if p.Token.IsKeywordLike("PER") {
		// Preserve syntax acceptance: OPTIONAL CALL PER () is rejected during analysis, not parsing.
		per = p.expectKeywordLike("PER").Pos
		p.expect("(")
		p.expect(")")
	}

	// PER selects a named TVF. Without PER, "(" begins an inline call only for (vars) { ... }.
	// Every other form is a named TVF.
	if !per.Invalid() {
		return p.parseGQLCallNamedTVF(optional, call, per)
	}

	if p.Token.Kind == "(" {
		// Could be inline vars list or start of something else — look ahead for "{" after ")"
		if p.lookaheadGQLCallInline() {
			return p.parseGQLCallInline(optional, call)
		}
	}

	return p.parseGQLCallNamedTVF(optional, call, per)
}

func (p *Parser) lookaheadGQLCallInline() bool {
	lexer := p.cloneLexer()
	defer func() { p.Lexer = lexer }()
	if p.Token.Kind != "(" {
		return false
	}
	p.nextToken()
	// skip comma-separated idents
	if p.Token.Kind != ")" {
		for {
			if p.Token.Kind != token.TokenIdent {
				return false
			}
			p.nextToken()
			if p.Token.Kind == "," {
				p.nextToken()
				continue
			}
			break
		}
	}
	if p.Token.Kind != ")" {
		return false
	}
	p.nextToken()
	return p.Token.Kind == "{"
}

func (p *Parser) parseGQLCallInline(optional, call token.Pos) *ast.GQLInlineCall {
	lparen := p.expect("(").Pos
	var vars []*ast.Ident
	if p.Token.Kind != ")" {
		vars = parseCommaSeparatedList(p, p.parseIdent)
	}
	rparen := p.expect(")").Pos
	lbrace := p.expect("{").Pos
	var graphClause *ast.GQLGraphClause
	if p.Token.IsKeywordLike("GRAPH") {
		graphClause = p.parseGQLGraphClause()
	}
	query := p.parseGQLMultiLinearQueryStatementUntilRbrace()
	rbrace := p.expect("}").Pos
	if p.Token.IsKeywordLike("YIELD") {
		p.panicfAtToken(&p.Token, "yield is not supported with inline CALL (...) { ... }")
	}
	return &ast.GQLInlineCall{
		Optional:    optional,
		Call:        call,
		Lparen:      lparen,
		Rparen:      rparen,
		Lbrace:      lbrace,
		Rbrace:      rbrace,
		Vars:        vars,
		GraphClause: graphClause,
		Query:       query,
	}
}

func (p *Parser) parseGQLCallNamedTVF(optional, call, per token.Pos) *ast.GQLTVFCall {
	// PER () applies only to named TVF CALL, never to inline (vars) { ... }.
	if !per.Invalid() && p.Token.Kind == "(" {
		if p.lookaheadGQLCallInline() {
			p.panicfAtToken(&p.Token, "per () is not supported with inline CALL (...) { ... }")
		}
	}
	name := p.parsePath()
	tvf := p.parseTVFCall(name.Idents)
	yield := p.tryParseGQLCallYield()
	return &ast.GQLTVFCall{
		Optional: optional,
		Call:     call,
		Per:      per,
		TVF:      tvf,
		Yield:    yield,
	}
}

func (p *Parser) tryParseGQLCallYield() *ast.GQLCallYield {
	if !p.Token.IsKeywordLike("YIELD") {
		return nil
	}
	yield := p.expectKeywordLike("YIELD").Pos
	items := parseCommaSeparatedList(p, p.parseGQLCallYieldItem)
	return &ast.GQLCallYield{Yield: yield, Items: items}
}

func (p *Parser) parseGQLCallYieldItem() *ast.GQLCallYieldItem {
	name := p.parseIdent()
	alias := p.tryParseAsAlias(withRequiredAs)
	return &ast.GQLCallYieldItem{Name: name, Alias: alias}
}

func (p *Parser) parseGQLMatch() *ast.GQLMatch {
	optional := token.InvalidPos
	if p.Token.IsKeywordLike("OPTIONAL") {
		optional = p.expectKeywordLike("OPTIONAL").Pos
	}
	match := p.expectKeywordLike("MATCH").Pos
	hint := p.tryParseHint()
	pattern := p.parseGQLGraphPattern()

	return &ast.GQLMatch{
		Optional: optional,
		Match:    match,
		Hint:     hint,
		Pattern:  pattern,
	}
}

func (p *Parser) parseGQLGraphPattern() *ast.GQLGraphPattern {
	paths := parseCommaSeparatedList(p, p.parseGQLTopLevelPathPattern)
	where := p.tryParseWhere()

	return &ast.GQLGraphPattern{
		Paths: paths,
		Where: where,
	}
}

func (p *Parser) parseGQLTopLevelPathPattern() *ast.GQLTopLevelPathPattern {
	hint := p.tryParseHint()

	var variable *ast.Ident
	var searchPrefix *ast.GQLPathSearchPrefix
	var mode *ast.GQLPathModeClause

	// A prefix-like non-reserved keyword can also be a path variable. Resolve
	// the unambiguous "identifier =" form before trying a search prefix.
	if p.Token.Kind == token.TokenIdent {
		lexer := p.cloneLexer()
		p.parseIdent()
		isVariable := p.Token.Kind == "="
		p.Lexer = lexer
		if isVariable {
			variable = p.parseIdent()
			p.expect("=")
		}
	}

	if p.Token.Kind == "ALL" || p.Token.Kind == "ANY" ||
		p.Token.IsKeywordLike("SHORTEST") || p.Token.IsKeywordLike("CHEAPEST") {
		searchPrefix = p.parseGQLPathSearchPrefix()
	}

	if p.Token.IsKeywordLike("WALK") || p.Token.IsKeywordLike("TRAIL") ||
		p.Token.IsKeywordLike("SIMPLE") || p.Token.IsKeywordLike("ACYCLIC") {
		if searchPrefix != nil {
			p.panicfAtToken(&p.Token, "a path pattern can have either a path mode or a path search prefix, but not both")
		}
		mode = p.parseGQLPathMode()
	}

	pattern := p.parseGQLPathPattern()

	return &ast.GQLTopLevelPathPattern{
		Hint:         hint,
		Variable:     variable,
		SearchPrefix: searchPrefix,
		Mode:         mode,
		Path:         pattern,
	}
}

func (p *Parser) parseGQLPathSearchPrefix() *ast.GQLPathSearchPrefix {
	start := p.Token.Pos
	var prefix ast.GQLSearchPrefix
	var end token.Pos
	var count ast.IntValue

	switch {
	case p.Token.Kind == "ALL":
		end = p.Token.End
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("SHORTEST"):
			prefix = ast.GQLSearchPrefixAllShortest
			end = p.Token.End
			p.nextToken()
		case p.Token.IsKeywordLike("CHEAPEST"):
			prefix = ast.GQLSearchPrefixAllCheapest
			end = p.Token.End
			p.nextToken()
		default:
			prefix = ast.GQLSearchPrefixAll
		}
	case p.Token.Kind == "ANY":
		end = p.Token.End
		p.nextToken()
		switch {
		case p.Token.IsKeywordLike("SHORTEST"):
			prefix = ast.GQLSearchPrefixAnyShortest
			end = p.Token.End
			p.nextToken()
		case p.Token.IsKeywordLike("CHEAPEST"):
			prefix = ast.GQLSearchPrefixAnyCheapest
			end = p.Token.End
			p.nextToken()
		case p.Token.Kind == token.TokenInt, p.Token.Kind == token.TokenParam, p.Token.Kind == "CAST":
			// ANY k — Spanner syntax-accepts; runtime may feature-gate.
			prefix = ast.GQLSearchPrefixAny
			count = p.parseIntValue()
			end = count.End()
		default:
			prefix = ast.GQLSearchPrefixAny
		}
	case p.Token.IsKeywordLike("SHORTEST"):
		// SHORTEST k only (bare SHORTEST without count is a Syntax error on Spanner).
		p.nextToken()
		if p.Token.Kind != token.TokenInt && p.Token.Kind != token.TokenParam && p.Token.Kind != "CAST" {
			p.panicfAtToken(&p.Token, "bare SHORTEST path search prefix is not supported; use ANY SHORTEST or SHORTEST <count>")
		}
		prefix = ast.GQLSearchPrefixShortest
		count = p.parseIntValue()
		end = count.End()
	case p.Token.IsKeywordLike("CHEAPEST"):
		p.nextToken()
		if p.Token.Kind != token.TokenInt && p.Token.Kind != token.TokenParam && p.Token.Kind != "CAST" {
			p.panicfAtToken(&p.Token, "bare CHEAPEST path search prefix is not supported; use ANY CHEAPEST or CHEAPEST <count>")
		}
		prefix = ast.GQLSearchPrefixCheapest
		count = p.parseIntValue()
		end = count.End()
	default:
		p.panicfAtToken(&p.Token, "expected ALL, ANY, SHORTEST, or CHEAPEST, but: %s", p.Token.Kind)
	}

	return &ast.GQLPathSearchPrefix{
		StartPos: start,
		EndPos:   end,
		Prefix:   prefix,
		Count:    count,
	}
}

func (p *Parser) parseGQLPathMode() *ast.GQLPathModeClause {
	id := p.expect(token.TokenIdent)
	start := id.Pos

	var mode ast.GQLPathMode
	switch {
	case id.IsKeywordLike("WALK"):
		mode = ast.GQLPathModeWalk
	case id.IsKeywordLike("TRAIL"):
		mode = ast.GQLPathModeTrail
	case id.IsKeywordLike("SIMPLE"):
		mode = ast.GQLPathModeSimple
	case id.IsKeywordLike("ACYCLIC"):
		mode = ast.GQLPathModeAcyclic
	default:
		p.panicfAtToken(id, "expected WALK, TRAIL, SIMPLE, or ACYCLIC, but: %s", id.AsString)
	}

	end := id.End
	var suffix ast.GQLPathModeSuffix
	if p.Token.IsKeywordLike("PATH") {
		suffix = ast.GQLPathModeSuffixPath
		end = p.Token.End
		p.nextToken()
	} else if p.Token.IsKeywordLike("PATHS") {
		suffix = ast.GQLPathModeSuffixPaths
		end = p.Token.End
		p.nextToken()
	}

	return &ast.GQLPathModeClause{
		StartPos: start,
		EndPos:   end,
		Mode:     mode,
		Suffix:   suffix,
	}
}

func (p *Parser) parseGQLPathPattern() *ast.GQLPathPattern {
	var terms []*ast.GQLPathTerm
	terms = append(terms, p.parseGQLPathTerm())

	for {
		if p.Token.Kind == "@" || p.lookaheadGQLEdgePattern() || p.lookaheadGQLPathPrimary() {
			terms = append(terms, p.parseGQLPathTerm())
		} else {
			break
		}
	}

	return &ast.GQLPathPattern{
		Terms: terms,
	}
}

func (p *Parser) parseGQLPathTerm() *ast.GQLPathTerm {
	hint := p.tryParseHint()
	primary := p.parseGQLPathPrimary()
	quantifier := p.tryParseGQLQuantifier()

	if quantifier != nil {
		if _, ok := primary.(*ast.GQLNodePattern); ok {
			p.panicfAtPosition(quantifier.Pos(), quantifier.End(), "quantifier cannot be used on a node pattern")
		}
	}

	return &ast.GQLPathTerm{
		Hint:       hint,
		Primary:    primary,
		Quantifier: quantifier,
	}
}

func (p *Parser) lookaheadGQLPathPrimary() bool {
	return p.Token.Kind == "("
}

func (p *Parser) parseGQLPathPrimary() ast.GQLPathPrimary {
	switch p.Token.Kind {
	case "(":
		if p.lookaheadGQLSubpathPattern() {
			return p.parseGQLSubpathPattern()
		}
		return p.parseGQLNodePattern()
	case "-", "<", "->":
		return p.parseGQLEdgePattern()
	default:
		p.panicfAtToken(&p.Token, "expected path primary, but: %s", p.Token.Kind)
	}
	return nil
}

func (p *Parser) lookaheadGQLSubpathPattern() bool {
	lexer := p.cloneLexer()
	defer func() { p.Lexer = lexer }()

	p.expect("(")
	p.tryParseHint()
	if p.Token.Kind == ")" {
		return false
	}

	if p.lookaheadGQLEdgePattern() || p.Token.Kind == "(" {
		return true
	}

	if p.Token.IsKeywordLike("WALK") || p.Token.IsKeywordLike("TRAIL") ||
		p.Token.IsKeywordLike("SIMPLE") || p.Token.IsKeywordLike("ACYCLIC") {
		return true
	}

	return false
}

func (p *Parser) parseGQLSubpathPattern() *ast.GQLSubpathPattern {
	lparen := p.expect("(").Pos
	hint := p.tryParseHint()

	var mode *ast.GQLPathModeClause
	if p.Token.IsKeywordLike("WALK") || p.Token.IsKeywordLike("TRAIL") ||
		p.Token.IsKeywordLike("SIMPLE") || p.Token.IsKeywordLike("ACYCLIC") {
		mode = p.parseGQLPathMode()
	}

	pathPattern := p.parseGQLPathPattern()
	where := p.tryParseWhere()
	rparen := p.expect(")").Pos

	return &ast.GQLSubpathPattern{
		Lparen: lparen,
		Rparen: rparen,
		Hint:   hint,
		Mode:   mode,
		Path:   pathPattern,
		Where:  where,
	}
}

func (p *Parser) tryParseGQLQuantifier() ast.GQLQuantifier {
	switch p.Token.Kind {
	case "*":
		pos := p.Token.Pos
		p.nextToken()
		return &ast.GQLSymbolQuantifier{OpPos: pos, Op: ast.GQLQuantifierOpZeroOrMore}
	case "+":
		pos := p.Token.Pos
		p.nextToken()
		return &ast.GQLSymbolQuantifier{OpPos: pos, Op: ast.GQLQuantifierOpOneOrMore}
	case "{":
		lbrace := p.expect("{").Pos
		var low, high ast.IntValue
		comma := token.InvalidPos

		if p.Token.Kind != "," {
			low = p.parseIntValue()
		}

		if p.Token.Kind == "," {
			comma = p.expect(",").Pos
			if p.Token.Kind != "}" {
				high = p.parseIntValue()
			}
		}

		rbrace := p.expect("}").Pos

		if comma.Invalid() {
			return &ast.GQLFixedQuantifier{
				Lbrace: lbrace,
				Rbrace: rbrace,
				Count:  low,
			}
		}

		return &ast.GQLBoundedQuantifier{
			Lbrace: lbrace,
			Rbrace: rbrace,
			Low:    low,
			High:   high,
			Comma:  comma,
		}
	}
	return nil
}

func (p *Parser) parseGQLNodePattern() *ast.GQLNodePattern {
	lparen := p.expect("(").Pos
	filler := p.parseGQLElementPatternFiller()
	rparen := p.expect(")").Pos

	return &ast.GQLNodePattern{
		Lparen:  lparen,
		Rparen:  rparen,
		Pattern: filler,
	}
}

func (p *Parser) lookaheadGQLEdgePattern() bool {
	return p.Token.Kind == "-" || p.Token.Kind == "<" || p.Token.Kind == "->"
}

func (p *Parser) parseGQLEdgePattern() *ast.GQLEdgePattern {
	start := p.Token.Pos
	var leftArrow bool
	if p.Token.Kind == "<" {
		p.nextToken()
		if p.Token.Space != "" || len(p.Token.Comments) > 0 {
			p.panicfAtToken(&p.Token, "no space allowed between '<' and '-'")
		}
		leftArrow = true
	}

	if leftArrow && p.Token.Kind == "->" {
		p.panicfAtToken(&p.Token, "bidirectional edge pattern '<->' is not supported")
	}

	if p.Token.Kind == "->" {
		end := p.Token.End
		p.nextToken()
		return &ast.GQLEdgePattern{
			StartPos:  start,
			EndPos:    end,
			Direction: ast.GQLEdgeDirectionRight,
		}
	}

	tok := p.expect("-")
	// abbreviated edge pattern "-" or "<-"
	if p.Token.Kind != "[" {
		dir := ast.GQLEdgeDirectionAny
		if leftArrow {
			dir = ast.GQLEdgeDirectionLeft
		}
		return &ast.GQLEdgePattern{
			StartPos:  start,
			EndPos:    tok.End,
			Direction: dir,
		}
	}

	// full edge pattern
	// "-" or "<-" followed by "["
	if p.Token.Space != "" || len(p.Token.Comments) > 0 {
		p.panicfAtToken(&p.Token, "no space allowed between '-' and '['")
	}
	p.expect("[")
	filler := p.parseGQLElementPatternFiller()
	p.expect("]")

	if p.Token.Space != "" || len(p.Token.Comments) > 0 {
		if p.Token.Kind == "->" {
			p.panicfAtToken(&p.Token, "no space allowed between ']' and '->'")
		} else {
			p.panicfAtToken(&p.Token, "no space allowed between ']' and '-'")
		}
	}

	var direction ast.GQLEdgeDirection
	var end token.Pos
	if p.Token.Kind == "->" {
		if leftArrow {
			p.panicfAtToken(&p.Token, "bidirectional edge pattern '<-[]->' is not supported")
		}
		end = p.Token.End
		p.nextToken()
		direction = ast.GQLEdgeDirectionRight
	} else {
		tok := p.expect("-")
		end = tok.End
		if leftArrow {
			direction = ast.GQLEdgeDirectionLeft
		} else {
			direction = ast.GQLEdgeDirectionAny
		}
	}

	return &ast.GQLEdgePattern{
		StartPos:  start,
		EndPos:    end,
		Direction: direction,
		Filler:    filler,
	}
}

func (p *Parser) lookaheadGQLElementVariable() bool {
	if p.Token.Kind != token.TokenIdent {
		return false
	}

	lexer := p.cloneLexer()
	defer func() {
		p.Lexer = lexer
	}()

	p.parseIdent() // skip identifier

	switch p.Token.Kind {
	case "IS", ":", "{", "WHERE", ")", "]":
		return true
	}

	return p.Token.IsKeywordLike("COST")
}

func (p *Parser) parseGQLElementPatternFiller() *ast.GQLElementPatternFiller {
	emptyPos := p.Token.Pos
	hint := p.tryParseHint()

	var variable *ast.Ident
	if p.lookaheadGQLElementVariable() {
		variable = p.parseIdent()
	}

	var label *ast.GQLLabelFilter
	if p.Token.Kind == "IS" || p.Token.Kind == ":" {
		pos := p.Token.Pos
		is, colon := token.InvalidPos, token.InvalidPos
		if p.Token.Kind == ":" {
			colon = pos
		} else {
			is = pos
		}
		p.nextToken()
		label = &ast.GQLLabelFilter{
			Is:    is,
			Colon: colon,
			Expr:  p.parseGQLLabelExpression(),
		}
	}

	var props *ast.GQLProperties
	if p.Token.Kind == "{" {
		props = p.parseGQLProperties()
	}

	where := p.tryParseWhere()

	if props != nil && where != nil {
		p.panicfAtPosition(where.Pos(), where.End(), "WHERE clause cannot be used together with property specification")
	}

	var cost ast.Expr
	if p.Token.IsKeywordLike("COST") {
		p.nextToken()
		cost = p.parseExpr()
	}

	if hint == nil && variable == nil && label == nil && props == nil && where == nil && cost == nil {
		return &ast.GQLElementPatternFiller{EmptyPos: emptyPos}
	}
	return &ast.GQLElementPatternFiller{
		EmptyPos:   token.InvalidPos,
		Hint:       hint,
		Variable:   variable,
		Label:      label,
		Properties: props,
		Where:      where,
		Cost:       cost,
	}
}

func (p *Parser) parseGQLLabelExpression() ast.GQLLabelExpression {
	return p.parseGQLLabelOr()
}

func (p *Parser) parseGQLLabelOr() ast.GQLLabelExpression {
	expr := p.parseGQLLabelAnd()
	for p.Token.Kind == "|" {
		p.nextToken()
		expr = &ast.GQLLabelBinaryExpr{
			Left:  expr,
			Op:    ast.GQLLabelOpOr,
			Right: p.parseGQLLabelAnd(),
		}
	}
	return expr
}

func (p *Parser) parseGQLLabelAnd() ast.GQLLabelExpression {
	expr := p.parseGQLLabelNot()
	for p.Token.Kind == "&" {
		p.nextToken()
		expr = &ast.GQLLabelBinaryExpr{
			Left:  expr,
			Op:    ast.GQLLabelOpAnd,
			Right: p.parseGQLLabelNot(),
		}
	}
	return expr
}

func (p *Parser) parseGQLLabelNot() ast.GQLLabelExpression {
	if p.Token.Kind == "!" {
		opPos := p.Token.Pos
		p.nextToken()
		return &ast.GQLLabelUnaryExpr{
			OpPos: opPos,
			Op:    ast.GQLLabelOpNot,
			Expr:  p.parseGQLLabelNot(),
		}
	}
	return p.parseGQLLabelPrimary()
}

func (p *Parser) parseGQLLabelPrimary() ast.GQLLabelExpression {
	switch p.Token.Kind {
	case "%":
		pos := p.Token.Pos
		p.nextToken()
		return &ast.GQLWildcardLabel{Percent: pos}
	case "(":
		lparen := p.expect("(").Pos
		expr := p.parseGQLLabelExpression()
		rparen := p.expect(")").Pos
		return &ast.GQLLabelParenExpr{
			Lparen: lparen,
			Rparen: rparen,
			Expr:   expr,
		}
	case token.TokenIdent:
		return &ast.GQLNameLabel{Name: p.parseIdent()}
	default:
		p.panicfAtToken(&p.Token, "expected label expression primary, but: %s", p.Token.Kind)
	}
	return nil
}

func (p *Parser) parseGQLProperties() *ast.GQLProperties {
	lbrace := p.expect("{").Pos
	fields := parseCommaSeparatedList(p, p.parseGQLPropertyField)
	rbrace := p.expect("}").Pos
	return &ast.GQLProperties{
		Lbrace: lbrace,
		Rbrace: rbrace,
		Fields: fields,
	}
}

func (p *Parser) parseGQLPropertyField() *ast.GQLPropertyField {
	name := p.parseIdent()
	p.expect(":")
	value := p.parseExpr()
	return &ast.GQLPropertyField{
		Name:  name,
		Value: value,
	}
}

func (p *Parser) parseGQLFilter() *ast.GQLFilter {
	filterPos := p.expectKeywordLike("FILTER").Pos
	var wherePos token.Pos
	if p.Token.Kind == "WHERE" {
		wherePos = p.expect("WHERE").Pos
	}
	expr := p.parseExpr()
	return &ast.GQLFilter{
		Filter: filterPos,
		Where:  wherePos,
		Expr:   expr,
	}
}

func (p *Parser) parseGQLFor() *ast.GQLFor {
	pos := p.expect("FOR").Pos
	ident := p.parseIdent()
	p.expect("IN")
	expr := p.parseExpr()
	withOffset := p.tryParseWithOffset(withRequiredAs)
	return &ast.GQLFor{
		For:        pos,
		Ident:      ident,
		Expr:       expr,
		WithOffset: withOffset,
	}
}

func (p *Parser) parseGQLLet() *ast.GQLLet {
	pos := p.expectKeywordLike("LET").Pos
	var items []*ast.GQLLetItem
	for {
		items = append(items, p.parseGQLLetItem())
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
	}
	return &ast.GQLLet{
		Let:   pos,
		Items: items,
	}
}

func (p *Parser) parseGQLLetItem() *ast.GQLLetItem {
	ident := p.parseIdent()
	p.expect("=")
	expr := p.parseExpr()
	return &ast.GQLLetItem{
		Ident: ident,
		Expr:  expr,
	}
}

func (p *Parser) parseGQLOrderBy() *ast.GQLOrderBy {
	pos := p.expect("ORDER").Pos
	p.expect("BY")
	items := parseCommaSeparatedList(p, p.parseGQLOrderByItem)
	return &ast.GQLOrderBy{
		Order: pos,
		Items: items,
	}
}

func (p *Parser) parseGQLOrderByItem() *ast.GQLOrderByItem {
	expr := p.parseExpr()
	var collate *ast.Collate
	if p.Token.Kind == "COLLATE" {
		collate = p.tryParseCollate()
	}

	var dir ast.Direction
	dirEnd := token.InvalidPos
	switch {
	case p.Token.Kind == "ASC" || p.Token.IsKeywordLike("ASCENDING"):
		dir = ast.DirectionAsc
		dirEnd = p.Token.End
		p.nextToken()
	case p.Token.Kind == "DESC" || p.Token.IsKeywordLike("DESCENDING"):
		dir = ast.DirectionDesc
		dirEnd = p.Token.End
		p.nextToken()
	}

	return &ast.GQLOrderByItem{
		DirEnd:  dirEnd,
		Expr:    expr,
		Collate: collate,
		Dir:     dir,
	}
}

func (p *Parser) parseGQLLimit() *ast.GQLLimit {
	pos := p.expect("LIMIT").Pos
	limit := p.parseIntValue()
	return &ast.GQLLimit{
		LimitPos: pos,
		Limit:    limit,
	}
}

func (p *Parser) parseGQLOffset() *ast.GQLOffset {
	pos := p.Token.Pos
	var keyword string
	if p.Token.IsKeywordLike("OFFSET") {
		keyword = p.expectKeywordLike("OFFSET").Raw
	} else {
		keyword = p.expectKeywordLike("SKIP").Raw
	}
	offset := p.parseIntValue()
	return &ast.GQLOffset{
		OffsetPos: pos,
		Keyword:   keyword,
		Offset:    offset,
	}
}

func (p *Parser) parseGQLWith() *ast.GQLWith {
	pos := p.expect("WITH").Pos
	allOrDistinct := p.tryParseAllOrDistinct()
	items := p.parseGQLReturnItemList()
	groupBy := p.tryParseGroupBy()

	return &ast.GQLWith{
		With:          pos,
		AllOrDistinct: allOrDistinct,
		Items:         items,
		GroupBy:       groupBy,
	}
}

func (p *Parser) parseGQLReturn() *ast.GQLReturn {
	pos := p.expectKeywordLike("RETURN").Pos
	allOrDistinct := p.tryParseAllOrDistinct()

	items := p.parseGQLReturnItemList()

	groupBy := p.tryParseGroupBy()
	var orderBy *ast.GQLOrderBy
	if p.Token.Kind == "ORDER" {
		orderBy = p.parseGQLOrderBy()
	}

	var offset *ast.GQLOffset
	if p.Token.IsKeywordLike("OFFSET") || p.Token.IsKeywordLike("SKIP") {
		offset = p.parseGQLOffset()
	}

	var limit *ast.GQLLimit
	if p.Token.Kind == "LIMIT" {
		limit = p.parseGQLLimit()
	}

	return &ast.GQLReturn{
		Return:        pos,
		AllOrDistinct: allOrDistinct,
		Items:         items,
		GroupBy:       groupBy,
		OrderBy:       orderBy,
		Offset:        offset,
		Limit:         limit,
	}
}

func (p *Parser) parseGQLReturnItemList() []*ast.GQLReturnItem {
	var items []*ast.GQLReturnItem
	for {
		items = append(items, p.parseGQLReturnItem())
		if p.Token.Kind != "," {
			break
		}
		p.nextToken()
	}
	return items
}

func (p *Parser) parseGQLReturnItem() *ast.GQLReturnItem {
	if p.Token.Kind == "*" {
		pos := p.expect("*").Pos
		return &ast.GQLReturnItem{
			Star: pos,
		}
	}

	expr := p.parseExpr()
	alias := p.tryParseAsAlias(withRequiredAs)
	return &ast.GQLReturnItem{
		Star:  token.InvalidPos,
		Expr:  expr,
		Alias: alias,
	}
}

// ================================================================================
//
// Utilities
//
// ================================================================================

// parseCommaSeparatedList parses a comma separated list of nodes parsed by `doParse`.
//
// `doParse` should be a reference to a method of `Parser`. That is, this function should always be used on a single line, e.g.:
//
//	columns := parseCommaSeparatedList(p, p.parseIdent)
//
// TODO: create a linter for this.
func parseCommaSeparatedList[T ast.Node](p *Parser, doParse func() T) []T {
	nodes := []T{doParse()}
	for p.Token.Kind == "," {
		p.nextToken()
		nodes = append(nodes, doParse())
	}
	return nodes
}

func (p *Parser) expect(kind token.TokenKind) *token.Token {
	if p.Token.Kind != kind {
		p.panicfAtToken(&p.Token, "expected token: %s, but: %s", kind, p.Token.Kind)
	}
	t := p.Token.Clone()
	p.nextToken()
	return t
}

func (p *Parser) expectIdent(s string) *token.Token {
	id := p.expect(token.TokenIdent)
	if !id.IsIdent(s) {
		p.panicfAtToken(id, "expected identifier: %s, but: %s", s, token.QuoteSQLIdent(id.AsString))
	}
	return id
}

func (p *Parser) expectKeywordLike(s string) *token.Token {
	id := p.expect(token.TokenIdent)
	if !id.IsKeywordLike(s) {
		if char.EqualFold(id.AsString, s) {
			p.panicfAtToken(id, "pseudo keyword %s cannot encloses with backquote", s)
		} else {
			p.panicfAtToken(id, "expected pseudo keyword: %s, but: %s", s, token.QuoteSQLIdent(id.AsString))
		}
	}
	return id
}

func (p *Parser) errorfAtToken(tok *token.Token, msg string, params ...any) *Error {
	return &Error{
		Message:  fmt.Sprintf(msg, params...),
		Position: p.Position(tok.Pos, tok.End),
	}
}

func (p *Parser) panicfAtToken(tok *token.Token, msg string, params ...any) {
	panic(p.errorfAtToken(tok, msg, params...))
}

func (p *Parser) parseRenameTableTo() *ast.RenameTableTo {
	old := p.parseIdent()
	p.expect("TO")
	new := p.parseIdent()

	return &ast.RenameTableTo{
		Old: old,
		New: new,
	}
}

func (p *Parser) parseRenameTable(pos token.Pos) *ast.RenameTable {
	p.expectKeywordLike("TABLE")
	tos := parseCommaSeparatedList(p, p.parseRenameTableTo)

	return &ast.RenameTable{
		Rename: pos,
		Tos:    tos,
	}

}

func (p *Parser) nextToken() {
	p.Lexer.nextToken(false)
}

// cloneLexer copies the current lexer state for backtracking.
func (p *Parser) cloneLexer() *Lexer {
	// To avoid `staticcheck` warning `QF1008 - Omit embedded fields from selector expression`,
	// we need to assign `p.Lexer` to a local variable first.
	l := p.Lexer
	return l.Clone()
}
