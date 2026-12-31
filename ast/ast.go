// Package ast provides AST nodes definitions.
//
// The definitions of ASTs are based on the following document.
//
//   - https://cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language
//   - https://cloud.google.com/spanner/docs/query-syntax
//
// Each Node's documentation describes its syntax (SQL representation) in a text/template
// fashion with thw following custom functions.
//
//   - sql node: Returns the SQL representation of node.
//   - sqlOpt node: Like sql node, but returns the empty string if node is nil.
//   - sqlJoin sep nodes: Concatenates the SQL representations of nodes with sep.
//   - sqlIdentQuote x: Quotes the given identifier string if needed.
//   - sqlStringQuote s: Returns the SQL quoted string of s.
//   - sqlBytesQuote bs: Returns the SQL quotes bytes of bs.
//   - tokenJoin toks: Concateates the string representations of tokens.
//   - isnil v: Checks whether v is nil or others.
//
// Each Node's documentation has pos and end information using the following EBNF.
//
//	PosChoice -> PosExpr ("||" PosExpr)*
//	PosExpr   -> PosAtom ("+" IntAtom)*
//	PosAtom   -> PosVar | NodeExpr "." ("pos" | "end")
//	NodeExpr  -> NodeAtom | "(" NodeAtom ("??" NodeAtom)* ")"
//	NodeAtom  -> NodeVar | NodeSliceVar "[" (IntAtom | "$") "]"
//	IntAtom   -> IntVal
//	           | "len" "(" StringVar ")"
//	           | "(" BoolVar "?" IntAtom ":" IntAtom ")"
//	IntVal    -> "0" | "1" | ...
//
//	(PosVar, NodeVar, NodeSliceVar, and BoolVar are derived by its struct definition.)
package ast

// NOTE: ast.go and ast_*.go are used for automatic generation, so these files are conventional.

// NOTE: This file defines AST nodes and they are used for automatic generation,
//       so this file is conventional.
//
// Conventions:
//
//   - Each node interface (except for Node) must have isXXX method (XXX is a name of the interface itself).
//   - `isXXX` methods must be defined after the interface definition
//     and the receiver must be the non-pointer node struct type.
//   - Each node struct must have pos and end comments.
//   - Each node struct must have template lines in its doc comment.
//   - The fields of each node must be ordered by the position.

//go:generate go run ../tools/gen-ast-pos/main.go -astfile ast.go -constfile ast_const.go -outfile pos.go
//go:generate go run ../tools/gen-ast-expr-impls/main.go -astfile ast.go -constfile ast_const.go -outfile expr_impls_test.go

import (
	"github.com/cloudspannerecosystem/memefish/token"
)

// Node is base interface of Spanner SQL AST nodes.
type Node interface {
	Pos() token.Pos
	End() token.Pos

	// Convert AST node into SQL source string (a.k.a. Unparse).
	SQL() string
}

// Statement represents toplevel statement node of Spanner SQL.
type Statement interface {
	Node
	isStatement()
}

// The order of this list follows the official documentation:
//
// - https://cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language
// - https://cloud.google.com/spanner/docs/reference/standard-sql/dml-syntax

func (BadStatement) isStatement()        {}
func (BadDDL) isStatement()              {}
func (BadDML) isStatement()              {}
func (QueryStatement) isStatement()      {}
func (GQLGraphQuery) isStatement()       {}
func (CreateSchema) isStatement()        {}
func (DropSchema) isStatement()          {}
func (CreateDatabase) isStatement()      {}
func (AlterDatabase) isStatement()       {}
func (CreateLocalityGroup) isStatement() {}
func (AlterLocalityGroup) isStatement()  {}
func (DropLocalityGroup) isStatement()   {}
func (CreatePlacement) isStatement()     {}
func (DropPlacement) isStatement()       {}
func (CreateProtoBundle) isStatement()   {}
func (AlterProtoBundle) isStatement()    {}
func (DropProtoBundle) isStatement()     {}
func (CreateTable) isStatement()         {}
func (AlterTable) isStatement()          {}
func (DropTable) isStatement()           {}
func (CreateQueue) isStatement()         {}
func (AlterQueue) isStatement()          {}
func (DropQueue) isStatement()           {}
func (RenameTable) isStatement()         {}
func (CreateIndex) isStatement()         {}
func (AlterIndex) isStatement()          {}
func (DropIndex) isStatement()           {}
func (CreateSearchIndex) isStatement()   {}
func (DropSearchIndex) isStatement()     {}
func (AlterSearchIndex) isStatement()    {}
func (CreateView) isStatement()          {}
func (DropView) isStatement()            {}
func (CreateChangeStream) isStatement()  {}
func (AlterChangeStream) isStatement()   {}
func (DropChangeStream) isStatement()    {}
func (CreateRole) isStatement()          {}
func (DropRole) isStatement()            {}
func (Grant) isStatement()               {}
func (Revoke) isStatement()              {}
func (CreateSequence) isStatement()      {}
func (AlterSequence) isStatement()       {}
func (DropSequence) isStatement()        {}
func (AlterStatistics) isStatement()     {}
func (CreateModel) isStatement()         {}
func (AlterModel) isStatement()          {}
func (DropModel) isStatement()           {}
func (Analyze) isStatement()             {}
func (CreateFunction) isStatement()      {}
func (DropFunction) isStatement()        {}
func (CreateVectorIndex) isStatement()   {}
func (AlterVectorIndex) isStatement()    {}
func (DropVectorIndex) isStatement()     {}
func (CreatePropertyGraph) isStatement() {}
func (DropPropertyGraph) isStatement()   {}
func (Insert) isStatement()              {}
func (Delete) isStatement()              {}
func (Update) isStatement()              {}
func (Call) isStatement()                {}

// QueryExpr represents query expression, which can be body of QueryStatement or subqueries.
// Select and FromQuery are leaf QueryExpr and others wrap other QueryExpr.
type QueryExpr interface {
	Node
	isQueryExpr()
}

func (BadQueryExpr) isQueryExpr()  {}
func (Select) isQueryExpr()        {}
func (Query) isQueryExpr()         {}
func (FromQuery) isQueryExpr()     {}
func (SubQuery) isQueryExpr()      {}
func (CompoundQuery) isQueryExpr() {}

// PipeOperator represents pipe operator node which can be appeared in Query.
type PipeOperator interface {
	Node
	isPipeOperator()
}

func (PipeSelect) isPipeOperator()    {}
func (PipeWhere) isPipeOperator()     {}
func (PipeAs) isPipeOperator()        {}
func (PipeAggregate) isPipeOperator() {}
func (PipeDrop) isPipeOperator()      {}
func (PipeSet) isPipeOperator()       {}
func (PipeLimit) isPipeOperator()     {}

// SelectItem represents expression in SELECT clause result columns list.
type SelectItem interface {
	Node
	isSelectItem()
}

func (Star) isSelectItem()           {}
func (DotStar) isSelectItem()        {}
func (Alias) isSelectItem()          {}
func (ExprSelectItem) isSelectItem() {}

// SelectAs represents AS VALUE/STRUCT/typename clause in SELECT clause.
type SelectAs interface {
	Node
	isSelectAs()
}

func (AsStruct) isSelectAs()   {}
func (AsValue) isSelectAs()    {}
func (AsTypeName) isSelectAs() {}

// TableExpr represents JOIN operands.
type TableExpr interface {
	Node
	isTableExpr()
}

func (Unnest) isTableExpr()            {}
func (TableName) isTableExpr()         {}
func (PathTableExpr) isTableExpr()     {}
func (SubQueryTableExpr) isTableExpr() {}
func (ParenTableExpr) isTableExpr()    {}
func (Join) isTableExpr()              {}
func (TVFCallExpr) isTableExpr()       {}
func (GraphTableExpr) isTableExpr()    {}

// JoinCondition represents condition part of JOIN expression.
type JoinCondition interface {
	Node
	isJoinCondition()
}

func (On) isJoinCondition()    {}
func (Using) isJoinCondition() {}

// Expr repersents an expression in SQL.
type Expr interface {
	Node
	isExpr()
}

func (BadExpr) isExpr()               {}
func (BinaryExpr) isExpr()            {}
func (UnaryExpr) isExpr()             {}
func (InExpr) isExpr()                {}
func (IsNullExpr) isExpr()            {}
func (IsBoolExpr) isExpr()            {}
func (IsUnknownExpr) isExpr()         {}
func (IsDistinctFromExpr) isExpr()    {}
func (IsSourceExpr) isExpr()          {}
func (IsDestinationExpr) isExpr()     {}
func (IsLabeledExpr) isExpr()         {}
func (BetweenExpr) isExpr()           {}
func (SelectorExpr) isExpr()          {}
func (IndexExpr) isExpr()             {}
func (CallExpr) isExpr()              {}
func (CountStarExpr) isExpr()         {}
func (CastExpr) isExpr()              {}
func (ExtractExpr) isExpr()           {}
func (WithExpr) isExpr()              {}
func (ReplaceFieldsExpr) isExpr()     {}
func (CaseExpr) isExpr()              {}
func (IfExpr) isExpr()                {}
func (ParenExpr) isExpr()             {}
func (ScalarSubQuery) isExpr()        {}
func (ArraySubQuery) isExpr()         {}
func (ExistsSubQuery) isExpr()        {}
func (ExistsGQLSubQuery) isExpr()     {}
func (ArrayGQLSubQuery) isExpr()      {}
func (ValueGQLSubQuery) isExpr()      {}
func (Param) isExpr()                 {}
func (Ident) isExpr()                 {}
func (Path) isExpr()                  {}
func (ArrayLiteral) isExpr()          {}
func (TupleStructLiteral) isExpr()    {}
func (TypelessStructLiteral) isExpr() {}
func (TypedStructLiteral) isExpr()    {}
func (NullLiteral) isExpr()           {}
func (BoolLiteral) isExpr()           {}
func (IntLiteral) isExpr()            {}
func (FloatLiteral) isExpr()          {}
func (StringLiteral) isExpr()         {}
func (BytesLiteral) isExpr()          {}
func (DateLiteral) isExpr()           {}
func (TimestampLiteral) isExpr()      {}
func (NumericLiteral) isExpr()        {}
func (JSONLiteral) isExpr()           {}
func (IntervalLiteralSingle) isExpr() {}
func (IntervalLiteralRange) isExpr()  {}
func (NewConstructor) isExpr()        {}
func (BracedNewConstructor) isExpr()  {}
func (BracedConstructor) isExpr()     {}

// SubscriptSpecifier represents specifier of subscript operators.
type SubscriptSpecifier interface {
	Node
	isSubscriptSpecifier()
}

func (ExprArg) isSubscriptSpecifier()                   {}
func (SubscriptSpecifierKeyword) isSubscriptSpecifier() {}

// Arg represents argument of function call.
type Arg interface {
	Node
	isArg()
}

func (ExprArg) isArg()     {}
func (SequenceArg) isArg() {}
func (LambdaArg) isArg()   {}

type TVFArg interface {
	Node
	isTVFArg()
}

func (ExprArg) isTVFArg()  {}
func (ModelArg) isTVFArg() {}
func (TableArg) isTVFArg() {}

// NullHandlingModifier represents IGNORE/RESPECT NULLS of aggregate function calls
type NullHandlingModifier interface {
	Node
	isNullHandlingModifier()
}

func (IgnoreNulls) isNullHandlingModifier()  {}
func (RespectNulls) isNullHandlingModifier() {}

// HavingModifier represents HAVING clause of aggregate function calls.
type HavingModifier interface {
	Node
	isHavingModifier()
}

func (HavingMax) isHavingModifier() {}
func (HavingMin) isHavingModifier() {}

// InCondition is right-side value of IN operator.
type InCondition interface {
	Node
	isInCondition()
}

func (UnnestInCondition) isInCondition()      {}
func (SubQueryInCondition) isInCondition()    {}
func (GQLSubQueryInCondition) isInCondition() {}
func (ValuesInCondition) isInCondition()      {}

// TypelessStructLiteralArg represents an argument of typeless STRUCT literals.
type TypelessStructLiteralArg interface {
	Node
	isTypelessStructLiteralArg()
}

func (ExprArg) isTypelessStructLiteralArg() {}
func (Alias) isTypelessStructLiteralArg()   {}

// NewConstructorArg represents an argument of NEW constructors.
type NewConstructorArg interface {
	Node
	isNewConstructorArg()
}

func (ExprArg) isNewConstructorArg() {}
func (Alias) isNewConstructorArg()   {}

// Type represents type node.
type Type interface {
	Node
	isType()
}

func (BadType) isType()    {}
func (SimpleType) isType() {}
func (ArrayType) isType()  {}
func (StructType) isType() {}
func (NamedType) isType()  {}

// IntValue represents integer values in SQL.
type IntValue interface {
	Node
	isIntValue()
}

func (Param) isIntValue()        {}
func (IntLiteral) isIntValue()   {}
func (CastIntValue) isIntValue() {}

// NumValue represents number values in SQL.
type NumValue interface {
	Node
	isNumValue()
}

func (Param) isNumValue()        {}
func (IntLiteral) isNumValue()   {}
func (FloatLiteral) isNumValue() {}
func (CastNumValue) isNumValue() {}

// StringValue represents string value in SQL.
type StringValue interface {
	Node
	isStringValue()
}

func (Param) isStringValue()         {}
func (StringLiteral) isStringValue() {}

// DDL represents data definition language in SQL.
//
// https://cloud.google.com/spanner/docs/data-definition-language
type DDL interface {
	Statement
	isDDL()
}

// The order of this list follows the official documentation:
//
// - https://cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language

func (BadDDL) isDDL()              {}
func (CreateSchema) isDDL()        {}
func (DropSchema) isDDL()          {}
func (CreateDatabase) isDDL()      {}
func (AlterDatabase) isDDL()       {}
func (CreateLocalityGroup) isDDL() {}
func (AlterLocalityGroup) isDDL()  {}
func (DropLocalityGroup) isDDL()   {}
func (CreatePlacement) isDDL()     {}
func (DropPlacement) isDDL()       {}
func (CreateProtoBundle) isDDL()   {}
func (AlterProtoBundle) isDDL()    {}
func (DropProtoBundle) isDDL()     {}
func (CreateTable) isDDL()         {}
func (AlterTable) isDDL()          {}
func (DropTable) isDDL()           {}
func (CreateQueue) isDDL()         {}
func (AlterQueue) isDDL()          {}
func (DropQueue) isDDL()           {}
func (RenameTable) isDDL()         {}
func (CreateIndex) isDDL()         {}
func (AlterIndex) isDDL()          {}
func (DropIndex) isDDL()           {}
func (CreateView) isDDL()          {}
func (CreateSearchIndex) isDDL()   {}
func (DropSearchIndex) isDDL()     {}
func (AlterSearchIndex) isDDL()    {}
func (DropView) isDDL()            {}
func (CreateChangeStream) isDDL()  {}
func (AlterChangeStream) isDDL()   {}
func (DropChangeStream) isDDL()    {}
func (CreateRole) isDDL()          {}
func (DropRole) isDDL()            {}
func (Grant) isDDL()               {}
func (Revoke) isDDL()              {}
func (CreateSequence) isDDL()      {}
func (AlterSequence) isDDL()       {}
func (DropSequence) isDDL()        {}
func (AlterStatistics) isDDL()     {}
func (CreateModel) isDDL()         {}
func (AlterModel) isDDL()          {}
func (DropModel) isDDL()           {}
func (Analyze) isDDL()             {}
func (CreateFunction) isDDL()      {}
func (DropFunction) isDDL()        {}
func (CreateVectorIndex) isDDL()   {}
func (AlterVectorIndex) isDDL()    {}
func (DropVectorIndex) isDDL()     {}
func (CreatePropertyGraph) isDDL() {}
func (DropPropertyGraph) isDDL()   {}

// Constraint represents table constraint of CONSTARINT clause.
type Constraint interface {
	Node
	isConstraint()
}

func (ForeignKey) isConstraint()      {}
func (Check) isConstraint()           {}
func (TablePrimaryKey) isConstraint() {}

// TableAlteration represents ALTER TABLE action.
type TableAlteration interface {
	Node
	isTableAlteration()
}

func (AddSynonym) isTableAlteration()               {}
func (DropSynonym) isTableAlteration()              {}
func (RenameTo) isTableAlteration()                 {}
func (AddColumn) isTableAlteration()                {}
func (AddTableConstraint) isTableAlteration()       {}
func (AddRowDeletionPolicy) isTableAlteration()     {}
func (DropColumn) isTableAlteration()               {}
func (DropConstraint) isTableAlteration()           {}
func (DropRowDeletionPolicy) isTableAlteration()    {}
func (ReplaceRowDeletionPolicy) isTableAlteration() {}
func (SetOnDelete) isTableAlteration()              {}
func (SetInterleaveIn) isTableAlteration()          {}
func (AlterColumn) isTableAlteration()              {}
func (AlterTableSetOptions) isTableAlteration()     {}

// QueueAlteration represents an ALTER QUEUE action.
type QueueAlteration interface {
	Node
	isQueueAlteration()
}

func (AddRowDeletionPolicy) isQueueAlteration()     {}
func (DropRowDeletionPolicy) isQueueAlteration()    {}
func (ReplaceRowDeletionPolicy) isQueueAlteration() {}
func (SetOnDelete) isQueueAlteration()              {}
func (SetInterleaveIn) isQueueAlteration()          {}
func (QueueSetOptions) isQueueAlteration()          {}

// ColumnDefaultSemantics is interface of DefaultExpr, GeneratedColumnExpr, IdentityColumn, AutoIncrement.
// They are change default value of column and mutually exclusive.
type ColumnDefaultSemantics interface {
	Node
	isColumnDefaultSemantics()
}

func (ColumnDefaultExpr) isColumnDefaultSemantics()   {}
func (GeneratedColumnExpr) isColumnDefaultSemantics() {}
func (IdentityColumn) isColumnDefaultSemantics()      {}
func (AutoIncrement) isColumnDefaultSemantics()       {}

type SequenceParam interface {
	Node
	isSequenceParam()
}

func (BitReversedPositive) isSequenceParam() {}
func (SkipRange) isSequenceParam()           {}
func (StartCounterWith) isSequenceParam()    {}

// ColumnAlteration represents ALTER COLUMN action in ALTER TABLE.
type ColumnAlteration interface {
	Node
	isColumnAlteration()
}

func (AlterColumnType) isColumnAlteration()          {}
func (AlterColumnSetOptions) isColumnAlteration()    {}
func (AlterColumnSetDefault) isColumnAlteration()    {}
func (AlterColumnDropDefault) isColumnAlteration()   {}
func (AlterColumnSetOnUpdate) isColumnAlteration()   {}
func (AlterColumnDropOnUpdate) isColumnAlteration()  {}
func (AlterColumnAlterIdentity) isColumnAlteration() {}

type IdentityAlteration interface {
	Node
	isIdentityAlteration()
}

func (RestartCounterWith) isIdentityAlteration() {}
func (SetSkipRange) isIdentityAlteration()       {}
func (SetNoSkipRange) isIdentityAlteration()     {}

// Privilege represents privileges specified by GRANT and REVOKE.
type Privilege interface {
	Node
	isPrivilege()
}

func (PrivilegeOnTable) isPrivilege()                          {}
func (PrivilegeOnQueue) isPrivilege()                          {}
func (PrivilegeOnAllTablesInSchema) isPrivilege()              {}
func (PrivilegeOnSequence) isPrivilege()                       {}
func (PrivilegeOnAllSequencesInSchema) isPrivilege()           {}
func (SelectPrivilegeOnChangeStream) isPrivilege()             {}
func (SelectPrivilegeOnAllChangeStreamsInSchema) isPrivilege() {}
func (SelectPrivilegeOnView) isPrivilege()                     {}
func (SelectPrivilegeOnAllViewsInSchema) isPrivilege()         {}
func (ExecutePrivilegeOnTableFunction) isPrivilege()           {}
func (UsagePrivilegeOnSchema) isPrivilege()                    {}
func (RolePrivilege) isPrivilege()                             {}

// TablePrivilege represents privileges on table.
type TablePrivilege interface {
	Node
	isTablePrivilege()
}

func (SelectPrivilege) isTablePrivilege() {}
func (InsertPrivilege) isTablePrivilege() {}
func (UpdatePrivilege) isTablePrivilege() {}
func (DeletePrivilege) isTablePrivilege() {}

// SchemaType represents types for schema.
type SchemaType interface {
	Node
	isSchemaType()
}

func (ScalarSchemaType) isSchemaType() {}
func (SizedSchemaType) isSchemaType()  {}
func (ArraySchemaType) isSchemaType()  {}
func (StructType) isSchemaType()       {}
func (NamedType) isSchemaType()        {}
func (BadType) isSchemaType()          {}

// IndexAlteration represents ALTER INDEX action.
type IndexAlteration interface {
	Node
	isIndexAlteration()
}

func (AddStoredColumn) isIndexAlteration()  {}
func (DropStoredColumn) isIndexAlteration() {}

// VectorIndexAlteration represents ALTER VECTOR INDEX action.
type VectorIndexAlteration interface {
	Node
	isVectorIndexAlteration()
}

func (VectorIndexSetOptions) isVectorIndexAlteration() {}
func (VectorIndexRebuild) isVectorIndexAlteration()    {}
func (AddStoredColumn) isVectorIndexAlteration()       {}
func (DropStoredColumn) isVectorIndexAlteration()      {}

// DML represents data manipulation language in SQL.
//
// https://cloud.google.com/spanner/docs/data-definition-language
type DML interface {
	Statement
	isDML()
}

func (BadDML) isDML() {}
func (Insert) isDML() {}
func (Delete) isDML() {}
func (Update) isDML() {}

// InsertInput represents input values of INSERT statement.
type InsertInput interface {
	Node
	isInsertInput()
}

func (ValuesInput) isInsertInput()   {}
func (SubQueryInput) isInsertInput() {}

// UpdateItem represents SET clause items in UPDATE.
type UpdateItem interface {
	Node
	isUpdateItem()
}

func (UpdateItemSetValue) isUpdateItem() {}
func (UpdateItemDML) isUpdateItem()      {}

// ConflictTarget represents conflict target in ON CONFLICT clause.
type ConflictTarget interface {
	Node
	isConflictTarget()
}

func (ConflictTargetColumns) isConflictTarget()      {}
func (ConflictTargetOnConstraint) isConflictTarget() {}

// ConflictAction represents conflict action in ON CONFLICT clause.
type ConflictAction interface {
	Node
	isConflictAction()
}

func (ConflictActionDoNothing) isConflictAction() {}
func (ConflictActionDoUpdate) isConflictAction()  {}

// ChangeStreamFor represents FOR clause in CREATE/ALTER CHANGE STREAM statement.
type ChangeStreamFor interface {
	Node
	isChangeStreamFor()
}

func (ChangeStreamForAll) isChangeStreamFor()    {}
func (ChangeStreamForTables) isChangeStreamFor() {}

// ChangeStreamAlteration represents ALTER CHANGE STREAM action.
type ChangeStreamAlteration interface {
	Node
	isChangeStreamAlteration()
}

func (ChangeStreamSetFor) isChangeStreamAlteration()     {}
func (ChangeStreamDropForAll) isChangeStreamAlteration() {}
func (ChangeStreamSetOptions) isChangeStreamAlteration() {}

// ================================================================================
//
// Bad Node
//
// ================================================================================

// BadNode is a placeholder node for a source code containing syntax errors.
//
//	{{.Tokens | tokenJoin}}
type BadNode struct {
	// pos = NodePos
	// end = NodeEnd

	NodePos, NodeEnd token.Pos

	Tokens []*token.Token
}

// BadStatement is a BadNode for Statement.
//
//	{{.Hint | sqlOpt}} {{.BadNode | sql}}
type BadStatement struct {
	// pos = (Hint ?? BadNode).pos
	// end = BadNode.end

	Hint    *Hint
	BadNode *BadNode
}

// BadQueryExpr is a BadNode for QueryExpr.
//
//	{{.BadNode | sql}}
type BadQueryExpr struct {
	// pos = BadNode.pos
	// end = BadNode.end

	Hint    *Hint
	BadNode *BadNode
}

// BadExpr is a BadNode for Expr.
//
//	{{.BadNode | sql}}
type BadExpr struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// BadType is a BadNode for Type.
//
//	{{.BadNode | sql}}
type BadType struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// BadDDL is a BadNode for DDL.
//
//	{{.BadNode | sql}}
type BadDDL struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// BadDML is a BadNode for DML.
//
//	{{.Hint | sqlOpt}} {{.BadNode | sql}}
type BadDML struct {
	// pos = (Hint ?? BadNode).pos
	// end = BadNode.end

	Hint    *Hint // optional
	BadNode *BadNode
}

// ================================================================================
//
// SELECT
//
// ================================================================================

// QueryStatement is query statement node.
//
//	{{.Hint | sqlOpt}} {{.Query | sql}}
type QueryStatement struct {
	// pos = (Hint ?? Query).pos
	// end = Query.end

	Hint  *Hint // optional
	Query QueryExpr
}

// Query is query expression node with optional CTE, ORDER BY, LIMIT, and pipe operators.
// Usually, it is used as outermost QueryExpr in SubQuery and QueryStatement
//
//	{{.With | sqlOpt}}
//	{{.Query | sql}}
//	{{.OrderBy | sqlOpt}}
//	{{.Limit | sqlOpt}}
//	{{.PipeOperators | sqlJoin ", "}}
//
// https://cloud.google.com/spanner/docs/query-syntax
type Query struct {
	// pos = (With ?? Query).pos
	// end = (PipeOperators[$] ?? ForUpdate ?? Limit ?? OrderBy ?? Query).end

	With  *With
	Query QueryExpr

	OrderBy       *OrderBy   // optional
	Limit         *Limit     // optional
	ForUpdate     *ForUpdate // optional
	PipeOperators []PipeOperator
}

// ForUpdate is FOR UPDATE node.
//
//	FOR UPDATE
type ForUpdate struct {
	// pos = For
	// end = Update + 6

	For, Update token.Pos
}

// Hint is hint node.
//
//	@{{"{"}}{{.Records | sqlJoin ","}}{{"}"}}
type Hint struct {
	// pos = Atmark
	// end = Rbrace + 1

	Atmark token.Pos // position of "@"
	Rbrace token.Pos // position of "}"

	Records []*HintRecord // len(Records) > 0
}

// HintRecord is hint record node.
//
//	{{.Key | sql}}={{.Value | sql}}
type HintRecord struct {
	// pos = Key.pos
	// end = Value.end

	Key   *Path
	Value Expr
}

// With is with clause node.
//
//	WITH {{.CTEs | sqlJoin ","}}
type With struct {
	// pos = With
	// end = CTEs[$].end

	With token.Pos // position of "WITH" keyword

	CTEs []*CTE
}

// CTE is common table expression node.
//
//	{{.Name}} AS ({{.QueryExpr}})
type CTE struct {
	// pos = Name.pos
	// end = Rparen + 1

	Rparen token.Pos // position of ")"

	Name      *Ident
	QueryExpr QueryExpr
}

// Select is SELECT statement node.
//
//	SELECT
//	  {{.AllOrDistinct}}
//	  {{.As | sqlOpt}}
//	  {{.Results | sqlJoin ","}}
//	  {{.From | sqlOpt}}
//	  {{.Where | sqlOpt}}
//	  {{.GroupBy | sqlOpt}}
//	  {{.Having | sqlOpt}}
type Select struct {
	// pos = Select
	// end = (Having ?? GroupBy ?? Where ?? From ?? Results[$]).end

	Select token.Pos // position of "select" keyword

	AllOrDistinct AllOrDistinct // optional
	As            SelectAs      // optional
	Results       []SelectItem  // len(Results) > 0
	From          *From         // optional
	Where         *Where        // optional
	GroupBy       *GroupBy      // optional
	Having        *Having       // optional
}

// AsStruct represents AS STRUCT node in SELECT clause.
//
//	AS STRUCT
type AsStruct struct {
	// pos = As
	// end = Struct + 6

	As     token.Pos
	Struct token.Pos
}

// AsValue represents AS VALUE node in SELECT clause.
//
//	AS VALUE
type AsValue struct {
	// pos = As
	// end = Value + 5

	As    token.Pos
	Value token.Pos
}

// AsTypeName represents AS typename node in SELECT clause.
// A single-component type named VALUE needs quotes to distinguish it from AS VALUE.
//
//	AS {{.TypeName | sql}}
type AsTypeName struct {
	// pos = As
	// end = TypeName.end

	As       token.Pos
	TypeName *NamedType
}

// FromQuery is FROM query expression node.
//
//	FROM {{.From | sql}}
type FromQuery struct {
	// pos = From.pos
	// end = From.end

	From *From
}

// CompoundQuery is query expression node compounded by set operators.
// Note: A single CompoundQuery can express query expressions compounded by the same set operator.
// If there are mixed Op or Distinct in query expression, CompoundQuery will be nested.
//
//	{{.Queries | sqlJoin (printf "%s %s" .Op .AllOrDistinct)}}
type CompoundQuery struct {
	// pos = Queries[0].pos
	// end = Queries[$].end

	Op            SetOp
	AllOrDistinct AllOrDistinct
	Queries       []QueryExpr // len(Queries) >= 2
}

// SubQuery is parenthesized query expression node.
// Note: subquery expression is expressed as a ParenTableExpr. Maybe better to rename as like ParenQueryExpr?
//
//	({{.Query | sql}})
type SubQuery struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Query QueryExpr
}

// StarModifierExcept is EXCEPT node in Star and DotStar of SelectItem.
//
//	EXCEPT ({{Columns | sqlJoin ", "}})
type StarModifierExcept struct {
	// pos = Except
	// end = Rparen + 1

	Except token.Pos
	Rparen token.Pos

	Columns []*Ident
}

// StarModifierReplaceItem is a single item of StarModifierReplace.
//
//	{{.Expr | sql}} AS {{.Name | sql}}
type StarModifierReplaceItem struct {
	// pos = Expr.pos
	// end = Name.end

	Expr Expr
	Name *Ident
}

// StarModifierReplace is REPLACE node in Star and DotStar of SelectItem.
//
//	REPLACE ({{Columns | sqlJoin ", "}})
type StarModifierReplace struct {
	// pos = Replace
	// end = Rparen + 1

	Replace token.Pos
	Rparen  token.Pos

	Columns []*StarModifierReplaceItem
}

// Star is a single * in SELECT result columns list.
//
//	{{"*"}} {{.Except | sqlOpt}} {{.Replace | sqlOpt}}
//
// Note: The text/template notation escapes * to avoid normalize * to - by some formatters
// because the prefix * is ambiguous with bulletin list.
type Star struct {
	// pos = Star
	// end = (Replace ?? Except).end || Star + 1

	Star token.Pos // position of "*"

	Except  *StarModifierExcept  // optional
	Replace *StarModifierReplace // optional
}

// DotStar is expression with * in SELECT result columns list.
//
//	{{.Expr | sql}}.* {{.Except | sqlOpt}} {{.Replace | sqlOpt}}
type DotStar struct {
	// pos = Expr.pos
	// end = (Replace ?? Except).end || Star + 1

	Star token.Pos // position of "*"

	Expr    Expr
	Except  *StarModifierExcept  // optional
	Replace *StarModifierReplace // optional
}

// Alias is aliased expression by AS clause.
//
// Typically, this appears in SELECT result columns list, but this can appear in typeless STRUCT literals
// and NEW constructors.
//
//	{{.Expr | sql}} {{.As | sql}}
type Alias struct {
	// pos = Expr.pos
	// end = As.end

	Expr Expr
	As   *AsAlias
}

// AsAlias is AS clause node for general purpose.
//
// It is used in Alias node and some JoinExpr nodes.
//
//	{{if not .As.Invalid}}AS {{end}}{{.Alias | sql}}
type AsAlias struct {
	// pos = As || Alias.pos
	// end = Alias.end

	As token.Pos // position of "AS" keyword, optional

	Alias *Ident
}

// ExprSelectItem is Expr wrapper for SelectItem.
//
//	{{.Expr | sql}}
type ExprSelectItem struct {
	// pos = Expr.pos
	// end = Expr.end

	Expr Expr
}

// From is FROM clause node.
//
//	FROM {{.Source | sql}}
type From struct {
	// pos = From
	// end = Source.end

	From token.Pos // position of "FROM" keyword

	Source TableExpr
}

// Where is WHERE clause node.
//
//	WHERE {{.Expr | sql}}
type Where struct {
	// pos = Where
	// end = Expr.end

	Where token.Pos // position of "WHERE" keyword

	Expr Expr
}

// GroupBy is GROUP BY clause node.
//
//	GROUP {{.Hint | sqlOpt}} BY {{.Exprs | sqlJoin ","}}
type GroupBy struct {
	// pos = Group
	// end = Exprs[$].end

	Group token.Pos // position of "GROUP" keyword

	Hint  *Hint  // optional
	Exprs []Expr // len(Exprs) > 0
}

// Having is HAVING clause node.
//
//	HAVING {{.Expr | sql}}
type Having struct {
	// pos = Having
	// end = Expr.end

	Having token.Pos // position of "HAVING" keyword

	Expr Expr
}

// OrderBy is ORDER BY clause node.
//
//	ORDER BY {{.Items | sqlJoin ","}}
type OrderBy struct {
	// pos = Order
	// end = Items[$].end

	Order token.Pos // position of "ORDER" keyword

	Items []*OrderByItem // len(Items) > 0
}

// OrderByItem is expression node in ORDER BY clause list.
//
//	{{.Expr | sql}} {{.Collate | sqlOpt}} {{.Direction}}
type OrderByItem struct {
	// pos = Expr.pos
	// end = DirPos + len(Dir) || (Collate ?? Expr).end

	DirPos token.Pos // position of Dir

	Expr    Expr
	Collate *Collate  // optional
	Dir     Direction // optional
}

// Collate is COLLATE clause node in ORDER BY item.
//
//	COLLATE {{.Value | sql}}
type Collate struct {
	// pos = Collate
	// end = Value.end

	Collate token.Pos // position of "COLLATE" keyword

	Value StringValue
}

// Limit is LIMIT clause node.
//
//	LIMIT {{.Count | sql}} {{.Offset | sqlOpt}}
type Limit struct {
	// pos = Limit
	// end = (Offset ?? Count).end

	Limit token.Pos // position of "LIMIT" keyword

	Count  IntValue
	Offset *Offset // optional
}

// Offset is OFFSET clause node in LIMIT clause.
//
//	OFFSET {{.Value | sql}}
type Offset struct {
	// pos = Offset
	// end = Value.end

	Offset token.Pos // position of "OFFSET" keyword

	Value IntValue
}

// ================================================================================
//
// Pipe Operators
//
// Must be the same order in document.
// https://github.com/google/zetasql/blob/master/docs/pipe-syntax.md#pipe-operators
// TODO: The reference should be Spanner reference when it is supported.
//
// ================================================================================

// PipeSelect is SELECT pipe operator node.
//
//	|> SELECT {{.AllOrDistinct}} {{.As | sqlOpt}} {{.Results | sqlJoin ", "}}
type PipeSelect struct {
	// pos = Pipe
	// end = Results[$].end

	Pipe token.Pos // position of "|>"

	AllOrDistinct AllOrDistinct // optional
	As            SelectAs      // optional
	Results       []SelectItem  // len(Results) > 0
}

// PipeWhere is WHERE pipe operator node.
//
//	|> WHERE {{.Expr | sql}}
type PipeWhere struct {
	// pos = Pipe
	// end = Expr.end

	Pipe token.Pos // position of "|>"

	Expr Expr
}

// PipeAs is AS pipe operator node.
//
//	|> AS {{.Alias | sql}}
type PipeAs struct {
	// pos = Pipe
	// end = Alias.end

	Pipe  token.Pos // position of "|>"
	Alias *Ident
}

// PipeAggregate is AGGREGATE pipe operator node.
//
//	|> AGGREGATE {{.Items | sqlJoin ", "}} {{.GroupBy | sqlOpt}}
type PipeAggregate struct {
	// pos = Pipe
	// end = GroupBy.end || TrailingComma + 1 || Items[$].end

	Pipe          token.Pos // position of "|>"
	TrailingComma token.Pos // position of trailing ",", optional

	Items   []*PipeAggregateItem
	GroupBy *PipeAggregateGroupBy // optional
}

// PipeAggregateItem is an expression in an AGGREGATE pipe operator.
//
//	{{.Expr | sql}} {{.As | sqlOpt}} {{.Dir}}
type PipeAggregateItem struct {
	// pos = Expr.pos
	// end = DirPos + len(Dir) || (As ?? Expr).end

	DirPos token.Pos // position of Dir

	Expr Expr
	As   *AsAlias  // optional
	Dir  Direction // optional
}

// PipeAggregateGroupBy is a GROUP BY or GROUP AND ORDER BY clause in an AGGREGATE pipe operator.
//
//	GROUP {{if not .And.Invalid}}AND ORDER {{end}}BY {{if not .Lparen.Invalid}}(){{else}}{{.Items | sqlJoin ", "}}{{end}}
type PipeAggregateGroupBy struct {
	// pos = Group
	// end = Rparen + 1 || TrailingComma + 1 || Items[$].end

	Group  token.Pos // position of "GROUP" keyword
	And    token.Pos // position of "AND" keyword, optional
	Order  token.Pos // position of "ORDER" keyword, optional
	By     token.Pos // position of "BY" keyword
	Lparen token.Pos // position of "(", optional
	Rparen token.Pos // position of ")", optional

	TrailingComma token.Pos // position of trailing ",", optional

	Items []*PipeAggregateGroupByItem
}

// PipeAggregateGroupByItem is an expression in the grouping list of an AGGREGATE pipe operator.
//
//	{{.Expr | sql}} {{.As | sqlOpt}} {{.Dir}}
type PipeAggregateGroupByItem struct {
	// pos = Expr.pos
	// end = DirPos + len(Dir) || (As ?? Expr).end

	DirPos token.Pos // position of Dir

	Expr Expr
	As   *AsAlias  // optional
	Dir  Direction // optional
}

// PipeDrop is DROP pipe operator node.
//
//	|> DROP {{.Columns | sqlJoin ", "}}
type PipeDrop struct {
	// pos = Pipe
	// end = Columns[$].end

	Pipe token.Pos // position of "|>"

	Columns []*Ident // len(Columns) > 0
}

// PipeSet is SET pipe operator node.
//
//	|> SET {{.Items | sqlJoin ", "}}
type PipeSet struct {
	// pos = Pipe
	// end = Items[$].end

	Pipe token.Pos // position of "|>"

	Items []*PipeSetItem // len(Items) > 0
}

// PipeSetItem is a single assignment in PipeSet.
//
//	{{.Column | sql}} = {{.Expr | sql}}
type PipeSetItem struct {
	// pos = Column.pos
	// end = Expr.end

	Column *Ident
	Equal  token.Pos // position of "="
	Expr   Expr
}

// PipeLimit is LIMIT pipe operator node.
//
//	|> LIMIT {{.Count | sql}} {{.Offset | sqlOpt}}
type PipeLimit struct {
	// pos = Pipe
	// end = (Offset ?? Count).end

	Pipe token.Pos // position of "|>"

	Count  IntValue
	Offset *Offset // optional
}

// ================================================================================
//
// JOIN
//
// ================================================================================

// Unnest is UNNEST call in FROM clause.
//
//	UNNEST({{.Expr | sql}})
//	{{.Hint | sqlOpt}}
//	{{.As | sqlOpt}}
//	{{.WithOffset | sqlOpt}}
//	{{.Sample | sqlOpt}}
type Unnest struct {
	// pos = Unnest
	// end = (Sample ?? WithOffset ?? As ?? Hint).end || Rparen + 1 || Expr.end

	Unnest token.Pos // position of "UNNEST"
	Rparen token.Pos // position of ")"

	Expr       Expr         // Path or Ident when Implicit is true
	Hint       *Hint        // optional
	As         *AsAlias     // optional
	WithOffset *WithOffset  // optional
	Sample     *TableSample // optional
}

// WithOffset is WITH OFFSET clause node after UNNEST call.
//
//	WITH OFFSET {{.As | sqlOpt}}
type WithOffset struct {
	// pos = With
	// end = As.end || Offset + 6

	With, Offset token.Pos // position of "WITH" and "OFFSET" keywords

	As *AsAlias // optional
}

// TableName is table name node in FROM clause.
//
//	{{.Table | sql}} {{.Hint | sqlOpt}} {{.As | sqlOpt}} {{.Sample | sqlOpt}}
type TableName struct {
	// pos = Table.pos
	// end = (Sample ?? As ?? Hint ?? Table).end

	Table  *Ident
	Hint   *Hint        // optional
	As     *AsAlias     // optional
	Sample *TableSample // optional
}

// PathTableExpr is path expression node in FROM clause.
// Parser cannot distinguish between `implicit UNNEST` and tables in a named schema.
// It is the job of a later phase to determine this distinction.
//
//	{{.Path | sql}} {{.Hint | sqlOpt}} {{.As | sqlOpt}} {{.Sample | sqlOpt}}
type PathTableExpr struct {
	// pos = Path.pos
	// end = (Sample ?? WithOffset ?? As ?? Hint ?? Path).end

	Path       *Path
	Hint       *Hint        // optional
	As         *AsAlias     // optional
	WithOffset *WithOffset  // optional
	Sample     *TableSample // optional
}

// SubQueryTableExpr is subquery inside JOIN expression.
//
//	({{.Query | sql}}) {{.As | sqlOpt}} {{.Sample | sqlOpt}}
type SubQueryTableExpr struct {
	// pos = Lparen
	// end = (Sample ?? As).end || Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Query  QueryExpr
	As     *AsAlias     // optional
	Sample *TableSample // optional
}

// ParenTableExpr is parenthesized JOIN expression.
//
//	({{.Source | sql}}) {{.Sample | sqlOpt}}
type ParenTableExpr struct {
	// pos = Lparen
	// end = Sample.end || Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Source TableExpr    // SubQueryJoinExpr (without As) or Join
	Sample *TableSample // optional
}

// Join is JOIN expression.
//
//	{{.Left | sql}}
//	  {{if eq .Op ","}} , {{else}} {{.Op}} {{.Method}} JOIN {{.Hint | sqlOpt}} {{end}}
//	  {{.Right | sql}}
//	{{.Cond | sqlOpt}}
type Join struct {
	// pos = Left.pos
	// end = (Cond ?? Right).end

	Left   TableExpr
	Op     JoinOp
	Method JoinMethod
	Hint   *Hint // optional
	Right  TableExpr

	// nil when Op is CrossJoin
	// optional when Right is PathTableExpr or Unnest
	// otherwise it must be set.
	Cond JoinCondition
}

// On is ON condition of JOIN expression.
//
//	ON {{.Expr | sql}}
type On struct {
	// pos = On
	// end = Expr.end

	On token.Pos // position of "ON" keyword

	Expr Expr
}

// Using is Using condition of JOIN expression.
//
//	USING ({{Idents | sqlJoin ","}})
type Using struct {
	// pos = Using
	// end = Rparen + 1

	Using  token.Pos // position of "USING" keyword
	Rparen token.Pos // position of ")"

	Idents []*Ident // len(Idents) > 0
}

// TableSample is TABLESAMPLE clause node.
//
//	TABLESAMPLE {{.Method}} {{.Size | sql}}
type TableSample struct {
	// pos = TableSample
	// end = Size.end

	TableSample token.Pos // position of "TABLESAMPLE" keyword

	Method TableSampleMethod
	Size   *TableSampleSize
}

// TableSampleSize is size part of TABLESAMPLE clause.
//
//	({{.Value | sql}} {{.Unit}})
type TableSampleSize struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Value NumValue
	Unit  TableSampleUnit
}

// ================================================================================
//
// Expr
//
// ================================================================================

// BinaryExpr is binary operator expression node.
//
//	{{.Left | sql}} {{.Op}} {{.Right | sql}}
type BinaryExpr struct {
	// pos = Left.pos
	// end = Right.end

	Op BinaryOp

	Left, Right Expr
}

// UnaryExpr is unary operator expression node.
//
//	{{.Op}} {{.Expr | sql}}
type UnaryExpr struct {
	// pos = OpPos
	// end = Expr.end

	OpPos token.Pos // position of Op

	Op   UnaryOp
	Expr Expr
}

// InExpr is IN expression node.
//
//	{{.Left | sql}} {{if .Not}}NOT{{end}} IN {{.Right | sql}}
type InExpr struct {
	// pos = Left.pos
	// end = Right.end

	Not   bool
	Left  Expr
	Right InCondition
}

// UnnestInCondition is UNNEST call at IN condition.
//
//	UNNEST({{.Expr | sql}})
type UnnestInCondition struct {
	// pos = Unnest
	// end = Rparen + 1

	Unnest token.Pos
	Rparen token.Pos

	Expr Expr
}

// SubQueryInCondition is subquery at IN condition.
//
//	({{.Query | sql}})
type SubQueryInCondition struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Query QueryExpr
}

// ValuesInCondition is parenthesized values at IN condition.
//
//	({{.Exprs | sqlJoin ","}})
type ValuesInCondition struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Exprs []Expr // len(Exprs) > 0
}

// IsNullExpr is IS NULL expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT{{end}} NULL
type IsNullExpr struct {
	// pos = Left.pos
	// end = Null + 4

	Null token.Pos // position of "NULL"

	Not  bool
	Left Expr
}

// IsBoolExpr is IS TRUE/FALSE expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT{{end}} {{if .Right}}TRUE{{else}}FALSE{{end}}
type IsBoolExpr struct {
	// pos = Left.pos
	// end = RightPos + (Right ? 4 : 5)

	RightPos token.Pos // position of Right

	Not   bool
	Left  Expr
	Right bool
}

// IsUnknownExpr is IS UNKNOWN expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT{{end}} UNKNOWN
type IsUnknownExpr struct {
	// pos = Left.pos
	// end = Unknown + 7

	Unknown token.Pos // position of "UNKNOWN"

	Not  bool
	Left Expr
}

// IsDistinctFromExpr is IS DISTINCT FROM expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT{{end}} DISTINCT FROM {{.Right | sql}}
type IsDistinctFromExpr struct {
	// pos = Left.pos
	// end = Right.end

	Not   bool
	Left  Expr
	Right Expr
}

// IsSourceExpr is IS SOURCE [OF] expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT {{end}}SOURCE{{if .Of.Invalid | not}} OF{{end}} {{.Right | sql}}
type IsSourceExpr struct {
	// pos = Left.pos
	// end = Right.end

	Of token.Pos // position of "OF", optional

	Not   bool
	Left  Expr
	Right Expr
}

// IsDestinationExpr is IS DESTINATION [OF] expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT {{end}}DESTINATION{{if .Of.Invalid | not}} OF{{end}} {{.Right | sql}}
type IsDestinationExpr struct {
	// pos = Left.pos
	// end = Right.end

	Of token.Pos // position of "OF", optional

	Not   bool
	Left  Expr
	Right Expr
}

// BetweenExpr is BETWEEN expression node.
//
//	{{.Left | sql}} {{if .Not}}NOT{{end}} BETWEEN {{.RightStart | sql}} AND {{.RightEnd | sql}}
type BetweenExpr struct {
	// pos = Left.pos
	// end = RightEnd.end

	Not                        bool
	Left, RightStart, RightEnd Expr
}

// SelectorExpr is struct field access expression node.
//
//	{{.Expr | sql}}.{{.Ident | sql}}
type SelectorExpr struct {
	// pos = Expr.pos
	// end = Ident.end

	Expr  Expr
	Ident *Ident
}

// IndexExpr is a subscript operator expression node.
// This node can be:
//   - array subscript operator
//   - struct subscript operator
//   - JSON subscript operator
//
// Note: The name IndexExpr is a historical reason, maybe better to rename to SubscriptExpr.
//
//	{{.Expr | sql}}[{{.Index | sql}}]
type IndexExpr struct {
	// pos = Expr.pos
	// end = Rbrack + 1

	Rbrack token.Pos // position of "]"

	Expr  Expr
	Index SubscriptSpecifier
}

// SubscriptSpecifierKeyword is subscript specifier with position keyword.
//
//	{{string(.Keyword)}}({{.Expr | sql}})
type SubscriptSpecifierKeyword struct {
	// pos = KeywordPos
	// end = Rparen + 1

	KeywordPos token.Pos // position of Keyword
	Rparen     token.Pos // position of ")"

	Keyword PositionKeyword
	Expr    Expr
}

// CallExpr is function call expression node.
// It can represent both regular function calls and aggregate function calls.
//
//	{{.Func | sql}}(
//		{{if .Distinct}}DISTINCT{{end}}
//		{{.Args | sqlJoin ", "}}
//		{{if len(.Args) > 0 && len(.NamedArgs) > 0}}, {{end}}
//		{{.NamedArgs | sqlJoin ", "}}
//		{{.NullHandling | sqlOpt}}
//		{{.Having | sqlOpt}}
//		{{.OrderBy | sqlOpt}}
//		{{.Limit | sqlOpt}}
//	)
//	{{.Hint | sqlOpt}}
type CallExpr struct {
	// pos = Func.pos
	// end = Hint.end || Rparen + 1

	Rparen token.Pos // position of ")"

	Func         *Path
	Distinct     bool
	Args         []Arg
	NamedArgs    []*NamedArg
	NullHandling NullHandlingModifier // optional
	Having       HavingModifier       // optional
	OrderBy      *OrderBy             // optional
	Limit        *Limit               // optional
	Hint         *Hint                // optional
}

// TVFCallExpr is table-valued function call expression node.
//
//	{{.Name | sql}}(
//		{{.Args | sqlJoin ", "}}
//		{{if len(.Args) > 0 && len(.NamedArgs) > 0}}, {{end}}
//		{{.NamedArgs | sqlJoin ", "}}
//	)
//	{{.Hint | sqlOpt}}
//	{{.As | sqlOpt}}
//	{{.Sample | sqlOpt}}
type TVFCallExpr struct {
	// pos = Name.pos
	// end = (Sample ?? As ?? Hint).end || Rparen + 1

	Rparen token.Pos // position of ")"

	Name      *Path
	Args      []TVFArg
	NamedArgs []*NamedArg
	Hint      *Hint        // optional
	As        *AsAlias     // optional
	Sample    *TableSample // optional
}

// ExprArg is argument of the generic function call.
//
//	{{.Expr | sql}}
type ExprArg struct {
	// pos = Expr.pos
	// end = Expr.end

	Expr Expr
}

// SequenceArg is argument of sequence function call.
//
//	SEQUENCE {{.Expr | sql}}
type SequenceArg struct {
	// pos = Sequence
	// end = Expr.end

	Sequence token.Pos // position of "SEQUENCE" keyword

	Expr Expr
}

// LambdaArg is lambda expression argument of the generic function call.
//
//	{{if .Lparen.Invalid}}{{.Args | sqlJoin ", "}}{{else}}({{.Args | sqlJoin ", "}}) -> {{.Expr | sql}}
//
// Note: Args won't be empty. If Lparen is not appeared, Args have exactly one element.
type LambdaArg struct {
	// pos = Lparen || Args[0].pos
	// end = Expr.end

	Lparen token.Pos // optional

	Args []*Ident // if Lparen.Invalid() then len(Args) = 1 else len(Args) > 0
	Expr Expr
}

// ModelArg is argument of model function call.
//
//	MODEL {{.Name | sql}}
type ModelArg struct {
	// pos = Model
	// end = Name.end

	Model token.Pos // position of "MODEL" keyword

	Name *Path
}

// TableArg is TABLE table_name argument of table valued function call.
//
//	TABLE {{.Name | sql}}
type TableArg struct {
	// pos = Table
	// end = Name.end

	Table token.Pos // position of "TABLE" keyword

	Name *Path
}

// NamedArg represents a name and value pair in named arguments
//
//	{{.Name | sql}} => {{.Value | sql}}
type NamedArg struct {
	// pos = Name.pos
	// end = Value.end

	Name  *Ident
	Value Expr
}

// IgnoreNulls represents IGNORE NULLS of aggregate function calls.
//
//	IGNORE NULLS
type IgnoreNulls struct {
	// pos = Ignore
	// end = Nulls + 5

	Ignore token.Pos
	Nulls  token.Pos
}

// RespectNulls represents RESPECT NULLS of aggregate function calls
//
//	RESPECT NULLS
type RespectNulls struct {
	// pos = Respect
	// end = Nulls + 5

	Respect token.Pos
	Nulls   token.Pos
}

// HavingMax represents HAVING MAX of aggregate function calls.
//
//	HAVING MAX {{Expr | sql}}
type HavingMax struct {
	// pos = Having
	// end = Expr.end

	Having token.Pos
	Expr   Expr
}

// HavingMin represents HAVING MIN of aggregate function calls.
//
//	HAVING MIN {{Expr | sql}}
type HavingMin struct {
	// pos = Having
	// end = Expr.end

	Having token.Pos
	Expr   Expr
}

// CountStarExpr is node just for COUNT(*).
//
//	COUNT(*)
type CountStarExpr struct {
	// pos = Count
	// end = Rparen + 1

	Count  token.Pos // position of "COUNT"
	Rparen token.Pos // position of ")"
}

// ExtractExpr is EXTRACT call expression node.
//
//	EXTRACT({{.Part | sql}} FROM {{.Expr | sql}} {{.AtTimeZone | sqlOpt}})
type ExtractExpr struct {
	// pos = Extract
	// end = Rparen + 1

	Extract token.Pos // position of "EXTRACT" keyword
	Rparen  token.Pos // position of ")"

	Part       *Ident
	Expr       Expr
	AtTimeZone *AtTimeZone // optional
}

// ReplaceFieldsArg is value AS field_path node in ReplaceFieldsExpr.
//
//	{{.Expr | sql}} AS {{.Field | sql}}
type ReplaceFieldsArg struct {
	// pos = Expr.pos
	// end = Field.end

	Expr  Expr
	Field *Path
}

// ReplaceFieldsExpr is REPLACE_FIELDS call expression node.
//
//	REPLACE_FIELDS({{.Expr.| sql}}, {{.Fields | sqlJoin ", "}})
type ReplaceFieldsExpr struct {
	// pos = ReplaceFields
	// end = Rparen + 1

	ReplaceFields token.Pos // position of "REPLACE_FIELDS" keyword
	Rparen        token.Pos // position of ")"

	Expr   Expr
	Fields []*ReplaceFieldsArg
}

// AtTimeZone is AT TIME ZONE clause in EXTRACT call.
//
//	AT TIME ZONE {{.Expr | sql}}
type AtTimeZone struct {
	// pos = At
	// end = Expr.end

	At token.Pos // position of "AT" keyword

	Expr Expr
}

// WithExprVar is "name AS expr" node in WITH expression.
//
//	{{.Name | sql}} AS {{.Expr | sql}}
type WithExprVar struct {
	// pos = Name.pos
	// end = Expr.end

	Name *Ident
	Expr Expr
}

// WithExpr is WITH expression node.
//
//	WITH({{.Vars | sqlJoin ", "}}, {{.Expr | sql}})
type WithExpr struct {
	// pos = With
	// end = Rparen + 1

	With   token.Pos // position of "WITH" keyword
	Rparen token.Pos // position of ")"

	Vars []*WithExprVar // len(Vars) > 0
	Expr Expr
}

// CastExpr is CAST/SAFE_CAST call expression node.
//
//	{{if .Safe}}SAFE_{{end}}CAST({{.Expr | sql}} AS {{.Type | sql}})
type CastExpr struct {
	// pos = Cast
	// end = Rparen + 1

	Cast   token.Pos // position of "CAST" keyword or "SAFE_CAST" pseudo keyword
	Rparen token.Pos // position of ")"

	Safe bool

	Expr Expr
	Type Type
}

// CaseExpr is CASE expression node.
//
//	CASE {{.Expr | sqlOpt}}
//	  {{.Whens | sqlJoin "\n"}}
//	  {{.Else | sqlOpt}}
//	END
type CaseExpr struct {
	// pos = Case
	// end = EndPos + 3

	Case, EndPos token.Pos // position of "CASE" and "END" keywords

	Expr  Expr        // optional
	Whens []*CaseWhen // len(Whens) > 0
	Else  *CaseElse   // optional
}

// CaseWhen is WHEN clause in CASE expression.
//
//	WHEN {{.Cond | sql}} THEN {{.Then | sql}}
type CaseWhen struct {
	// pos = When
	// end = Then.end

	When token.Pos // position of "WHEN" keyword

	Cond, Then Expr
}

// CaseElse is ELSE clause in CASE expression.
//
//	ELSE {{.Expr | sql}}
type CaseElse struct {
	// pos = Else
	// end = Expr.end

	Else token.Pos // position of "ELSE" keyword

	Expr Expr
}

// IfExpr is IF conditional expression.
// Because IF is SQL keyword, it can't be a normal CallExpr.
//
//	IF({{.Expr | sql}}, {{.TrueResult | sql}}, {{.ElseResult | sql}})
type IfExpr struct {
	// pos = If
	// end = Rparen + 1

	If     token.Pos // position of "IF" keyword
	Rparen token.Pos // position of ")"

	Expr       Expr
	TrueResult Expr
	ElseResult Expr
}

// ParenExpr is parenthesized expression node.
//
//	({{. | sql}})
type ParenExpr struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Expr Expr
}

// ScalarSubQuery is subquery in expression.
//
//	({{.Query | sql}})
type ScalarSubQuery struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Query QueryExpr
}

// ArraySubQuery is subquery in ARRAY call.
//
//	ARRAY({{.Query | sql}})
type ArraySubQuery struct {
	// pos = Array
	// end = Rparen + 1

	Array  token.Pos // position of "ARRAY" keyword
	Rparen token.Pos // position of ")"

	Query QueryExpr
}

// ExistsSubQuery is subquery in EXISTS call.
//
//	EXISTS {{.Hint | sqlOpt}} ({{.Query | sql}})
type ExistsSubQuery struct {
	// pos = Exists
	// end = Rparen + 1

	Exists token.Pos // position of "EXISTS" keyword
	Rparen token.Pos // position of ")"

	Hint  *Hint
	Query QueryExpr
}

// GQLExistsContent is the body of EXISTS { ... }.
type GQLExistsContent interface {
	Node
	isGQLExistsContent()
}

func (GQLMultiLinearQueryStatement) isGQLExistsContent() {}
func (GQLMatch) isGQLExistsContent()                     {}
func (GQLGraphPattern) isGQLExistsContent()              {}

// ExistsGQLSubQuery is EXISTS { ... } GQL subquery expression.
//
//	EXISTS {{.Hint | sqlOpt}} { {{.GraphClause | sqlOpt}} {{.Query | sql}} }
type ExistsGQLSubQuery struct {
	// pos = Exists
	// end = Rbrace + 1

	Exists token.Pos // position of "EXISTS"
	Rbrace token.Pos // position of "}"

	Hint        *Hint           // optional
	GraphClause *GQLGraphClause // optional
	Query       GQLExistsContent
}

// ArrayGQLSubQuery is ARRAY { gql_query_expr } expression.
//
//	ARRAY { {{.GraphClause | sqlOpt}} {{.Query | sql}} }
type ArrayGQLSubQuery struct {
	// pos = Array
	// end = Rbrace + 1

	Array  token.Pos // position of "ARRAY"
	Rbrace token.Pos // position of "}"

	GraphClause *GQLGraphClause // optional
	Query       *GQLMultiLinearQueryStatement
}

// ValueGQLSubQuery is VALUE { gql_query_expr } expression.
//
//	VALUE {{.Hint | sqlOpt}} { {{.GraphClause | sqlOpt}} {{.Query | sql}} }
type ValueGQLSubQuery struct {
	// pos = Value
	// end = Rbrace + 1

	Value  token.Pos // position of "VALUE"
	Rbrace token.Pos // position of "}"

	Hint        *Hint           // optional
	GraphClause *GQLGraphClause // optional
	Query       *GQLMultiLinearQueryStatement
}

// GQLSubQueryInCondition is IN { gql_query_expr } condition.
//
//	{ {{.GraphClause | sqlOpt}} {{.Query | sql}} }
type GQLSubQueryInCondition struct {
	// pos = Lbrace
	// end = Rbrace + 1

	Lbrace token.Pos // position of "{"
	Rbrace token.Pos // position of "}"

	GraphClause *GQLGraphClause // optional
	Query       *GQLMultiLinearQueryStatement
}

// ================================================================================
//
// Literal
//
// ================================================================================

// Param is Query parameter node.
//
//	@{{.Name}}
type Param struct {
	// pos = Atmark
	// end = Atmark + 1 + len(Name)

	Atmark token.Pos

	Name string
}

// Ident is identifier node.
//
//	{{.Name | sqlIdentQuote}}
type Ident struct {
	// pos = NamePos
	// end = NameEnd

	NamePos, NameEnd token.Pos // position of this name

	Name string
}

// Path is dot-chained identifier list.
// It can be simple name without dot.
//
//	{{.Idents | sqlJoin "."}}
type Path struct {
	// pos = Idents[0].pos
	// end = Idents[$].end

	Idents []*Ident // len(Idents) > 0
}

// ArrayLiteral is array literal node.
//
//	{{if .Array.Invalid | not}}ARRAY{{end}}{{if .Type}}<{{.Type | sql}}>{{end}}[{{.Values | sqlJoin ","}}]
type ArrayLiteral struct {
	// pos = Array || Lbrack
	// end = Rbrack + 1

	Array          token.Pos // position of "ARRAY" keyword, optional
	Lbrack, Rbrack token.Pos // position of "[" and "]"

	Type   Type // optional
	Values []Expr
}

// TupleStructLiteral is tuple syntax struct literal node.
//
//	({{.Values | sqlJoin ","}})
type TupleStructLiteral struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Values []Expr // len(Values) > 1
}

// TypedStructLiteral is typed struct literal node.
//
//	STRUCT<{{.Fields | sqlJoin ","}}>({{.Values | sqlJoin ","}})
type TypedStructLiteral struct {
	// pos = Struct
	// end = Rparen + 1

	Struct token.Pos // position of "STRUCT"
	Rparen token.Pos // position of ")"

	Fields []*StructField
	Values []Expr
}

// TypelessStructLiteral is typeless struct literal node.
//
//	STRUCT({{.Values | sqlJoin ","}})
type TypelessStructLiteral struct {
	// pos = Struct
	// end = Rparen + 1

	Struct token.Pos // position of "STRUCT"
	Rparen token.Pos // position of ")"

	Values []TypelessStructLiteralArg
}

// NullLiteral is just NULL literal.
//
//	NULL
type NullLiteral struct {
	// pos = Null
	// end = Null + 4

	Null token.Pos // position of "NULL"
}

// BoolLiteral is boolean literal node.
//
//	{{if .Value}}TRUE{{else}}FALSE{{end}}
type BoolLiteral struct {
	// pos = ValuePos
	// end = ValuePos + (Value ? 4 : 5)

	ValuePos token.Pos // position of this value

	Value bool
}

// IntLiteral is integer literal node.
//
//	{{.Value}}
type IntLiteral struct {
	// pos = ValuePos
	// end = ValueEnd

	ValuePos, ValueEnd token.Pos // position of this value

	Base  int // 10 or 16
	Value string
}

// FloatLiteral is floating point number literal node.
//
//	{{.Value}}
type FloatLiteral struct {
	// pos = ValuePos
	// end = ValueEnd

	ValuePos, ValueEnd token.Pos // position of this value

	Value string
}

// StringLiteral is string literal node.
//
//	{{.Value | sqlStringQuote}}
type StringLiteral struct {
	// pos = ValuePos
	// end = ValueEnd

	ValuePos, ValueEnd token.Pos // position of this value

	Value string
}

// BytesLiteral is bytes literal node.
//
//	B{{.Value | sqlBytesQuote}}
type BytesLiteral struct {
	// pos = ValuePos
	// end = ValueEnd

	ValuePos, ValueEnd token.Pos // position of this value

	Value []byte
}

// DateLiteral is date literal node.
//
//	DATE {{.Value | sql}}
type DateLiteral struct {
	// pos = Date
	// end = Value.end

	Date token.Pos // position of "DATE"

	Value *StringLiteral
}

// TimestampLiteral is timestamp literal node.
//
//	TIMESTAMP {{.Value | sql}}
type TimestampLiteral struct {
	// pos = Timestamp
	// end = Value.end

	Timestamp token.Pos // position of "TIMESTAMP"

	Value *StringLiteral
}

// NumericLiteral is numeric literal node.
//
//	NUMERIC {{.Value | sql}}
type NumericLiteral struct {
	// pos = Numeric
	// end = Value.end

	Numeric token.Pos // position of "NUMERIC"

	Value *StringLiteral
}

// JSONLiteral is JSON literal node.
//
//	JSON {{.Value | sql}}
type JSONLiteral struct {
	// pos = JSON
	// end = Value.end

	JSON token.Pos // position of "JSON"

	Value *StringLiteral
}

// IntervalLiteralSingle represents an interval literal with a single datetime part.
//
//	INTERVAL {{.Value}} {{.DateTimePart | sql}}
type IntervalLiteralSingle struct {
	// pos = Interval
	// end = DateTimePartEnd

	Interval        token.Pos // position of "INTERVAL" keyword
	DateTimePartEnd token.Pos

	Value IntValue

	DateTimePart DateTimePart
}

// IntervalLiteralRange represents an interval literal with a datetime part range.
//
//	INTERVAL {{.Value}} {{.StartingDateTimePart | sql}} TO {{.EndingDateTimePart | sql}}
type IntervalLiteralRange struct {
	// pos = Interval
	// end = EndingDateTimePartEnd

	Interval              token.Pos // position of "INTERVAL" keyword
	EndingDateTimePartEnd token.Pos

	Value *StringLiteral

	StartingDateTimePart DateTimePart
	EndingDateTimePart   DateTimePart
}

// ================================================================================
//
// NEW constructors
//
// ================================================================================

// BracedConstructorFieldValue represents value part of fields in BracedNewConstructor.
type BracedConstructorFieldValue interface {
	Node
	isBracedConstructorFieldValue()
}

func (BracedConstructor) isBracedConstructorFieldValue()               {}
func (BracedConstructorFieldValueExpr) isBracedConstructorFieldValue() {}

// NewConstructor represents NEW operator which creates a protocol buffer using a parenthesized list of arguments.
//
//	NEW {{.Type | sql}} ({{.Args | sqlJoin ", "}})
type NewConstructor struct {
	// pos = New
	// end = Rparen + 1

	New  token.Pos
	Type *NamedType

	Args []NewConstructorArg

	Rparen token.Pos
}

// BracedNewConstructor represents NEW operator which creates a protocol buffer using a map constructor.
//
//	NEW {{.Type | sql}} {{"{"}}{{"}"}}
type BracedNewConstructor struct {
	// pos = New
	// end = Body.end

	New token.Pos

	Type *NamedType
	Body *BracedConstructor
}

// BracedConstructor represents a single map constructor which is used in BracedNewConstructor.
// Actually, it is a top level Expr in syntax, but it is not permitted semantically in other place.
//
//	{{"{"}}{{.Fields | sqlJoin ", "}}{{"}"}}
type BracedConstructor struct {
	// pos = Lbrace
	// end = Rbrace + 1

	Lbrace, Rbrace token.Pos

	Fields []*BracedConstructorField
}

// BracedConstructorField represents a single field in BracedConstructor.
//
//	{{.Name | sql}} {{.Value | sql}}
type BracedConstructorField struct {
	// pos = Name.pos
	// end = Value.end

	Name  *Ident
	Value BracedConstructorFieldValue
}

// BracedConstructorFieldValueExpr represents a field value node.
//
//	: {{.Expr | sql}}
type BracedConstructorFieldValueExpr struct {
	// pos = Colon
	// end = Expr.end

	Colon token.Pos

	Expr Expr
}

// ================================================================================
//
// Type
//
// ================================================================================

// SimpleType is type node having no parameter like INT64, STRING.
//
//	{{.Name}}
type SimpleType struct {
	// pos = NamePos
	// end = NamePos + len(Name)

	NamePos token.Pos // position of this name

	Name ScalarTypeName
}

// ArrayType is array type node.
//
//	ARRAY<{{.Item | sql}}>
type ArrayType struct {
	// pos = Array
	// end = Gt + 1

	Array token.Pos // position of "ARRAY" keyword
	Gt    token.Pos // position of ">"

	Item Type
}

// StructType is struct type node.
//
//	STRUCT<{{.Fields | sqlJoin ","}}>
type StructType struct {
	// pos = Struct
	// end = Gt + 1

	Struct token.Pos // position of "STRUCT"
	Gt     token.Pos // position of ">"

	Fields []*StructField
}

// StructField is field in struct type node.
//
//	{{if .Ident}}{{.Ident | sql}}{{end}} {{.Type | sql}}
type StructField struct {
	// pos = (Ident ?? Type).pos
	// end = Type.end

	Ident *Ident
	Type  Type
}

// NamedType is named type node.
// It is currently PROTO or ENUM.
// Name is full qualified name, but it can be len(Name) == 1 if it doesn't contain ".".
//
//	{{.Path | sqlJoin "."}}
type NamedType struct {
	// pos = Path[0].pos
	// end = Path[$].end

	Path []*Ident // len(Path) > 0
}

// ================================================================================
//
// Cast for Special Cases
//
// ================================================================================

// CastIntValue is cast call in integer value context.
//
//	CAST({{.Expr | sql}} AS INT64)
type CastIntValue struct {
	// pos = Cast
	// end = Rparen + 1

	Cast   token.Pos // position of "CAST" keyword
	Rparen token.Pos // position of ")"

	Expr IntValue // IntLit or Param
}

// CasrNumValue is cast call in number value context.
//
//	CAST({{.Expr | sql}} AS {{.Type}})
type CastNumValue struct {
	// pos = Cast
	// end = Rparen + 1

	Cast   token.Pos // position of "CAST" keyword
	Rparen token.Pos // position of ")"

	Expr NumValue       // IntLit, FloatLit or Param
	Type ScalarTypeName // Int64Type or Float64Type
}

// ================================================================================
//
// DDL
//
// ================================================================================

// Options is generic OPTIONS clause node without key and value checking.
//
//	OPTIONS ({{.Records | sqlJoin ","}})
type Options struct {
	// pos = Options
	// end = Rparen + 1

	Options token.Pos // position of "OPTIONS" keyword
	Rparen  token.Pos // position of ")"

	Records []*OptionsDef // may be empty in some statements
}

// OptionsDef is single option definition for DDL statements.
//
//	{{.Name | sql}} = {{.Value | sql}}
type OptionsDef struct {
	// pos = Name.pos
	// end = Value.end

	Name  *Ident
	Value Expr
}

// CreateSchema is CREATE SCHEMA statement node.
//
//	CREATE {{if .OrReplace}}OR REPLACE{{end}} SCHEMA {{.Name | sql}}
type CreateSchema struct {
	// pos = Create
	// end = Name.end

	Create      token.Pos // position of "CREATE" keyword
	OrReplace   bool
	IfNotExists bool
	Name        *Ident
}

// DropSchema is DROP SCHEMA statement node.
//
//	DROP SCHEMA{{if .IfExists}} IF EXISTS{{end}} {{.Name | sql}}
type DropSchema struct {
	// pos = Drop
	// end = Name.end

	Drop     token.Pos // position of "DROP" keyword
	IfExists bool
	Name     *Ident
}

// CreateDatabase is CREATE DATABASE statement node.
//
//	CREATE DATABASE {{.Name | sql}}
type CreateDatabase struct {
	// pos = Create
	// end = Name.end

	Create token.Pos // position of "CREATE" keyword

	Name *Ident
}

// AlterDatabase is ALTER DATABASE statement node.
//
//	ALTER DATABASE {{.Name | sql}} SET {{.Options | sql}}
type AlterDatabase struct {
	// pos = Alter
	// end = Options.end

	Alter token.Pos // position of "ALTER" keyword

	Name    *Ident
	Options *Options
}

// CreateLocalityGroup is CREATE LOCALITY GROUP statement node.
//
//	CREATE LOCALITY GROUP {{.Name | sql}} {{.Options | sqlOpt}}
type CreateLocalityGroup struct {
	// pos = Create
	// end = (Options ?? Name).end

	Create token.Pos // position of "CREATE" keyword

	Name    *Ident
	Options *Options // optional
}

// AlterLocalityGroup is ALTER LOCALITY GROUP statement node.
//
//	ALTER LOCALITY GROUP {{.Name | sql}} SET {{.Options | sql}}
type AlterLocalityGroup struct {
	// pos = Alter
	// end = Options.end

	Alter token.Pos // position of "ALTER" keyword

	Name    *Ident
	Options *Options
}

// DropLocalityGroup is DROP LOCALITY GROUP statement node.
//
//	DROP LOCALITY GROUP {{.Name | sql}}
type DropLocalityGroup struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	Name *Ident
}

// CreatePlacement is CREATE PLACEMENT statement node.
//
//	CREATE PLACEMENT {{.Name | sql}} {{.Options | sqlOpt}}
type CreatePlacement struct {
	// pos = Create
	// end = (Options ?? Name).end

	Create token.Pos // position of "CREATE" keyword

	Name    *Ident
	Options *Options // optional
}

// DropPlacement is DROP PLACEMENT statement node.
//
//	DROP PLACEMENT {{.Name | sql}}
type DropPlacement struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	Name *Ident
}

// ================================================================================
//
// PROTO BUNDLE statements
//
// ================================================================================

// ProtoBundleTypes is parenthesized Protocol Buffers type names node IN CREATE/ALTER PROTO BUNDLE statement.
//
//	({{.Types | sqlJoin ", "}})
type ProtoBundleTypes struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos
	Types          []*NamedType
}

// CreateProtoBundle is CREATE PROTO BUNDLE statement node.
//
//	CREATE PROTO BUNDLE {{.Types, | sql}}
type CreateProtoBundle struct {
	// pos = Create
	// end = Types.end

	Create token.Pos // position of "CREATE" keyword

	Types *ProtoBundleTypes
}

// AlterProtoBundle is ALTER PROTO BUNDLE statement node.
//
//	ALTER PROTO BUNDLE {{.Insert | sqlOpt}} {{.Update | sqlOpt}} {{.Delete | sqlOpt}}
type AlterProtoBundle struct {
	// pos = Alter
	// end = (Delete ?? Update ?? Insert).end || Bundle + 6

	Alter  token.Pos // position of "ALTER" keyword
	Bundle token.Pos

	Insert *AlterProtoBundleInsert // optional
	Update *AlterProtoBundleUpdate // optional
	Delete *AlterProtoBundleDelete // optional
}

// AlterProtoBundleInsert is INSERT (proto_type_name, ...) node in ALTER PROTO BUNDLE.
//
//	INSERT {{.Types | sql}}
type AlterProtoBundleInsert struct {
	// pos = Insert
	// end = Types.end

	Insert token.Pos // position of "INSERT" pseudo keyword

	Types *ProtoBundleTypes
}

// AlterProtoBundleUpdate is UPDATE (proto_type_name, ...) node in ALTER PROTO BUNDLE.
//
//	UPDATE {{.Types | sql}}
type AlterProtoBundleUpdate struct {
	// pos = Update
	// end = Types.end

	Update token.Pos // position of "UPDATE" pseudo keyword

	Types *ProtoBundleTypes
}

// AlterProtoBundleDelete is DELETE (proto_type_name, ...) node in ALTER PROTO BUNDLE.
//
//	DELETE {{.Types | sql}}
type AlterProtoBundleDelete struct {
	// pos = Delete
	// end = Types.end

	Delete token.Pos // position of "DELETE" pseudo keyword

	Types *ProtoBundleTypes
}

// DropProtoBundle is DROP PROTO BUNDLE statement node.
//
//	DROP PROTO BUNDLE
type DropProtoBundle struct {
	// pos = Drop
	// end = Bundle + 6

	Drop   token.Pos // position of "DROP" pseudo keyword
	Bundle token.Pos // position of "BUNDLE" pseudo keyword
}

// CreateTable is CREATE TABLE statement node.
//
//	CREATE TABLE {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}} (
//	  {{.Columns | sqlJoin ","}}{{if and .Columns (or .TableConstrains .Synonym)}},{{end}}
//	  {{.TableConstraints | sqlJoin ","}}{{if and .TableConstraints .Synonym}},{{end}}
//	  {{.Synonym | sqlJoin ","}}
//	)
//	{{if .PrimaryKeys | isnil | not}}PRIMARY KEY ({{.PrimaryKeys | sqlJoin ","}}){{end}}
//	{{.Cluster | sqlOpt}}
//	{{.CreateRowDeletionPolicy | sqlOpt}}
//	{{if .Options}}, {{.Options | sqlOpt}}{{end}}
//
// Spanner SQL allows to mix `Columns` and `TableConstraints` and `Synonyms`,
// however they are separated in AST definition for historical reasons. If you want to get
// the original order of them, please sort them by their `Pos()`.
type CreateTable struct {
	// pos = Create
	// end = Options.end || RowDeletionPolicy.end || Cluster.end || PrimaryKeyRparen + 1 || Rparen + 1

	Create           token.Pos // position of "CREATE" keyword
	Rparen           token.Pos // position of ")" of end of column definitions
	PrimaryKeyRparen token.Pos // position of ")" of PRIMARY KEY clause, optional

	IfNotExists       bool
	Name              *Path
	Columns           []*ColumnDef
	TableConstraints  []*TableConstraint
	PrimaryKeys       []*IndexKey // nil when omitted; non-nil empty slice for PRIMARY KEY ()
	Synonyms          []*Synonym
	Cluster           *Cluster                 // optional
	RowDeletionPolicy *CreateRowDeletionPolicy // optional
	Options           *Options                 // optional
}

// CreateQueue is a CREATE QUEUE statement.
//
//	CREATE QUEUE {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}}
//	({{.Columns | sqlJoin ", "}}) PRIMARY KEY ({{.PrimaryKeys | sqlJoin ", "}})
//	{{.Cluster | sqlOpt}} {{.RowDeletionPolicy | sqlOpt}}
//	{{if .Options}}, {{.Options | sql}}{{end}}
type CreateQueue struct {
	// pos = Create
	// end = Options.end || RowDeletionPolicy.end || Cluster.end || PrimaryKeyRparen + 1

	Create            token.Pos
	PrimaryKeyRparen  token.Pos
	IfNotExists       bool
	Name              *Path
	Columns           []*ColumnDef             // len(Columns) > 0
	PrimaryKeys       []*IndexKey              // non-nil; empty for PRIMARY KEY ()
	Cluster           *Cluster                 // optional
	RowDeletionPolicy *CreateRowDeletionPolicy // optional
	Options           *Options                 // optional
}

// AlterQueue is an ALTER QUEUE statement.
//
//	ALTER QUEUE {{.Name | sql}} {{.QueueAlteration | sql}}
type AlterQueue struct {
	// pos = Alter
	// end = QueueAlteration.end

	Alter           token.Pos
	Name            *Path
	QueueAlteration QueueAlteration
}

// DropQueue is a DROP QUEUE statement.
//
//	DROP QUEUE {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropQueue struct {
	// pos = Drop
	// end = Name.end

	Drop     token.Pos
	IfExists bool
	Name     *Path
}

// QueueSetOptions is a SET OPTIONS action in ALTER QUEUE.
//
//	SET {{.Options | sql}}
type QueueSetOptions struct {
	// pos = Set
	// end = Options.end

	Set     token.Pos
	Options *Options
}

// Synonym is SYNONYM node in CREATE TABLE
//
//	SYNONYM ({.Name | sql})
type Synonym struct {
	// pos = Synonym
	// end = Rparen + 1

	Synonym token.Pos // position of "SYNONYM" pseudo keyword
	Rparen  token.Pos // position of ")"

	Name *Ident
}

// CreateSequence is CREATE SEQUENCE statement node.
//
//	CREATE SEQUENCE {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}} }}
//	{{.Params | sqlJoin " "}}
//	{{.Options | sql}}
type CreateSequence struct {
	// pos = Create
	// end = Options.end || Params[$].end || Name.end

	Create token.Pos // position of "CREATE" keyword

	Name        *Path
	IfNotExists bool
	Params      []SequenceParam // len(Params) >= 0
	Options     *Options        // optional
}

// SkipRange is SKIP RANGE node.
//
//	SKIP RANGE {{.Min | sql}}, {{.Max | sql}}
type SkipRange struct {
	// pos = Skip
	// end = Max.end

	Skip token.Pos // position of "SKIP" keyword

	Min, Max *IntLiteral
}

// StartCounterWith is START COUNTER WITH node.
//
//	START COUNTER WITH {{.Counter | sql}}
type StartCounterWith struct {
	// pos = Start
	// end = Counter.end

	Start token.Pos // position of "START" keyword

	Counter *IntLiteral
}

// BitReversedPositive is BIT_RESVERSED_POSITIVE node.
//
//	BIT_REVERSED_POSITIVE
type BitReversedPositive struct {
	// pos = BitReversedPositive
	// end = BitReversedPositive + 21

	BitReversedPositive token.Pos // position of "BIT_REVERSED_POSITIVE" keyword
}

// ColumnDef is column definition in CREATE TABLE and ALTER TABLE ADD COLUMN.
// Note: Some fields are not valid in ADD COLUMN.
//
//	{{.Name | sql}}
//	{{.Type | sql}} {{if .NotNull}}NOT NULL{{end}}
//	{{.DefaultSemantics | sqlOpt}}
//	{{.PlacementKey | sqlOpt}}
//	{{if .Hidden.Invalid | not)}}HIDDEN{{end}}
//	{{if .PrimaryKey}}PRIMARY KEY{{end}}
//	{{.Options | sqlOpt}}
type ColumnDef struct {
	// pos = Name.pos
	// end = Options.end || Key + 3 || Hidden + 6 || PlacementKey.end || DefaultSemantics.end || Null + 4 || Type.end

	Null token.Pos // position of "NULL"
	Key  token.Pos // position of "KEY" of PRIMARY KEY

	Name       *Ident
	Type       SchemaType
	NotNull    bool
	PrimaryKey bool

	DefaultSemantics ColumnDefaultSemantics // optional

	PlacementKey *PlacementKey // optional
	Hidden       token.Pos     // InvalidPos if not hidden
	Options      *Options      // optional
}

// PlacementKey is PLACEMENT KEY clause for a column.
//
//	PLACEMENT KEY
type PlacementKey struct {
	// pos = Placement
	// end = Key + 3

	Placement token.Pos // position of "PLACEMENT" pseudo keyword
	Key       token.Pos // position of "KEY" pseudo keyword
}

// ColumnDefaultExpr is a default value expression for the column.
//
//	DEFAULT ({{.Expr | sql}}) {{.OnUpdate | sqlOpt}}
type ColumnDefaultExpr struct {
	// pos = Default
	// end = OnUpdate.end || Rparen + 1

	Default token.Pos // position of "DEFAULT" keyword
	Rparen  token.Pos // position of ")" after default expression

	Expr     Expr
	OnUpdate *OnUpdate // optional
}

// OnUpdate is ON UPDATE clause for a column.
//
//	ON UPDATE ({{.Expr | sql}})
type OnUpdate struct {
	// pos = On
	// end = Rparen + 1

	On     token.Pos // position of "ON" keyword
	Rparen token.Pos // position of ")"

	Expr Expr
}

// GeneratedColumnExpr is generated column expression.
//
//	AS ({{.Expr | sql}}) {{if .IsStored}}STORED{{end}}
type GeneratedColumnExpr struct {
	// pos = As
	// end = Stored + 6 || Rparen + 1

	As     token.Pos // position of "AS" keyword
	Stored token.Pos // position of "STORED" keyword, optional
	Rparen token.Pos // position of ")"

	Expr Expr
}

// IdentityColumn is GENERATED BY DEFAULT AS IDENTITY node.
//
//	GENERATED BY DEFAULT AS IDENTITY {{if not(.Rparen.Invalid)}}({{.Params | sqlJoin " "}})
type IdentityColumn struct {
	// pos = Generated
	// end = Rparen + 1 || Identity + 8

	Generated token.Pos // position of "GENERATED" keyword
	Identity  token.Pos // position of "IDENTITY" keyword
	Rparen    token.Pos // position of ")", optional

	Params []SequenceParam //  if Rparen.Invalid() then len(Param) = 0 else len(Param) > 0
}

// AutoIncrement is AUTO_INCREMENT node.
//
//	AUTO_INCREMENT
type AutoIncrement struct {
	// pos = AutoIncrement
	// end = AutoIncrement + 14

	AutoIncrement token.Pos // position of "AUTO_INCREMENT"
}

// TableConstraint is table constraint in CREATE TABLE and ALTER TABLE.
//
//	{{if .Name}}CONSTRAINT {{.Name}}{{end}}{{.Constraint | sql}}
type TableConstraint struct {
	// pos = ConstraintPos || Constraint.pos
	// end = Constraint.end

	ConstraintPos token.Pos // position of "CONSTRAINT" keyword when Name presents

	Name       *Ident // optional
	Constraint Constraint
}

// TablePrimaryKey is primary key constraint in CREATE TABLE.
// Note: While it implements Constraint interface to be stored in TableConstraints,
// it is only used for anonymous style as Spanner doesn't support named primary keys.
//
//	PRIMARY KEY ({{.Columns | sqlJoin ", "}})
type TablePrimaryKey struct {
	// pos = Primary
	// end = Rparen + 1

	Primary token.Pos // position of "PRIMARY" keyword
	Rparen  token.Pos // position of ")" after columns

	Columns []*IndexKey
}

// ForeignKey is foreign key specifier in CREATE TABLE and ALTER TABLE.
//
//	FOREIGN KEY ({{.ColumnNames | sqlJoin ","}}) REFERENCES {{.ReferenceTable}} ({{.ReferenceColumns | sqlJoin ","}})
//	{{.OnDelete}} {{.Enforcement}}
type ForeignKey struct {
	// pos = Foreign
	// end = Enforced + 8 || OnDeleteEnd || Rparen + 1

	Foreign     token.Pos // position of "FOREIGN" keyword
	Rparen      token.Pos // position of ")" after reference columns
	OnDeleteEnd token.Pos // end position of ON DELETE clause
	Enforced    token.Pos // position of "ENFORCED", optional

	Columns          []*Ident
	ReferenceTable   *Path
	ReferenceColumns []*Ident       // len(ReferenceColumns) > 0
	OnDelete         OnDeleteAction // optional
	Enforcement      Enforcement    // optional
}

// Check is check constraint in CREATE TABLE and ALTER TABLE.
//
//	Check ({{.Expr}})
type Check struct {
	// pos = Check
	// end = Rparen + 1

	Check  token.Pos // position of "CHECK" keyword
	Rparen token.Pos // position of ")" after Expr

	Expr Expr
}

// IndexKey is index key specifier in CREATE TABLE and CREATE INDEX.
// Note: Expr is only valid in CREATE INDEX.
//
//	{{if .Name}}{{.Name | sql}}{{else}}({{.Expr | sql}}){{end}} {{.Dir}}
type IndexKey struct {
	// pos = Name.pos || Lparen
	// end = DirPos + len(Dir) || Name.end || Rparen + 1

	DirPos         token.Pos // position of Dir
	Lparen, Rparen token.Pos // position of "(" and ")" around Expr, optional

	// Name and Expr are mutually exclusive, but one must be set.
	Name *Ident    // optional
	Expr Expr      // optional
	Dir  Direction // optional
}

// Cluster is INTERLEAVE IN [PARENT] clause in CREATE TABLE.
//
//	, INTERLEAVE IN {{if .Enforced}}PARENT{{end}} {{.TableName | sql}} {{.OnDelete}}
type Cluster struct {
	// pos = Comma
	// end = OnDeleteEnd || TableName.end

	Comma       token.Pos // position of ","
	OnDeleteEnd token.Pos // end position of ON DELETE clause

	TableName *Path
	Enforced  bool           // true when PARENT is present
	OnDelete  OnDeleteAction // optional
}

// CreateRowDeletionPolicy is ROW DELETION POLICY clause in CREATE TABLE.
//
//	, {{.RowDeletionPolicy}}
type CreateRowDeletionPolicy struct {
	// pos = Comma
	// end = RowDeletionPolicy.end

	Comma token.Pos // position of ","

	RowDeletionPolicy *RowDeletionPolicy
}

// RowDeletionPolicy is ROW DELETION POLICY clause.
//
//	ROW DELETION POLICY (OLDER_THAN({{.ColymnName | sql}}, INTERVAL {{.NumDays}} DAY))
type RowDeletionPolicy struct {
	// pos = Row
	// end = Rparen + 1

	Row    token.Pos // position of "ROW"
	Rparen token.Pos // position of ")"

	ColumnName *Ident
	NumDays    *IntLiteral
}

// CreateView is CREATE VIEW statement node.
//
//	CREATE {{if .OrReplace}}OR REPLACE{{end}} VIEW {{.Name | sql}}
//	SQL SECURITY {{.SecurityType}} AS
//	{{.Query | sql}}
type CreateView struct {
	// pos = Create
	// end = Query.end

	Create token.Pos

	Name         *Path
	OrReplace    bool
	SecurityType SecurityType
	Query        QueryExpr
}

// DropView is DROP VIEW statement node.
//
//	DROP VIEW {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropView struct {
	// pos = Drop
	// end = Name.end

	Drop     token.Pos
	IfExists bool

	Name *Path
}

// AlterTable is ALTER TABLE statement node.
//
//	ALTER TABLE {{if .IfExists}}IF EXISTS {{end}}{{.Name | sql}} {{.TableAlteration | sql}}
type AlterTable struct {
	// pos = Alter
	// end = TableAlteration.end

	Alter token.Pos // position of "ALTER" keyword

	IfExists        bool
	Name            *Path
	TableAlteration TableAlteration
}

// AlterIndex is ALTER INDEX statement node.
//
//	ALTER INDEX {{.Name | sql}} {{.IndexAlteration | sql}}
type AlterIndex struct {
	// pos = Alter
	// end = IndexAlteration.end

	Alter token.Pos // position of "ALTER" keyword

	Name            *Path
	IndexAlteration IndexAlteration
}

// AlterSequence is ALTER SEQUENCE statement node.
//
//	ALTER SEQUENCE {{.Name | sql}}
//	{{if .Options}}SET {{.Options | sqlOpt}}{{end}}
//	{{.RestartCounterWith | sqlOpt}}
//	{{.SkipRange | sqlOpt}}
//	{{.NoSkipRange | sqlOpt}}
type AlterSequence struct {
	// pos = Alter
	// end = (NoSkipRange ?? SkipRange ?? RestartCounterWith ?? Options).end

	Alter token.Pos // position of "ALTER" keyword

	Name    *Path
	Options *Options // optional

	RestartCounterWith *RestartCounterWith // optional
	SkipRange          *SkipRange          // optional
	NoSkipRange        *NoSkipRange        // optional
}

// AlterChangeStream is ALTER CHANGE STREAM statement node.
//
//	ALTER CHANGE STREAM {{.Name | sql}} {{.ChangeStreamAlteration | sql}}
type AlterChangeStream struct {
	// pos = Alter
	// end = ChangeStreamAlteration.end

	Alter token.Pos // position of "ALTER" keyword

	Name                   *Ident
	ChangeStreamAlteration ChangeStreamAlteration
}

// AddSynonym is ADD SYNONYM node in ALTER TABLE.
//
//	ADD SYNONYM {{.Name | sql}}
type AddSynonym struct {
	// pos = Add
	// end = Name.end

	Add  token.Pos // position of "ADD" pseudo keyword
	Name *Ident
}

// DropSynonym is DROP SYNONYM node in ALTER TABLE.
//
//	DROP SYNONYM {{.Name | sql}}
type DropSynonym struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" pseudo keyword
	Name *Ident
}

// RenameTo is RENAME TO node in ALTER TABLE.
//
//	RENAME TO {{.Name | sql}}{{if .AddSynonym}}, {{.AddSynonym | sql}}{{end}}
type RenameTo struct {
	// pos = Rename
	// end = (AddSynonym ?? Name).end

	Rename token.Pos // position of "RENAME" pseudo keyword

	Name       *Ident
	AddSynonym *AddSynonym // optional
}

// AddColumn is ADD COLUMN clause in ALTER TABLE.
//
//	ADD COLUMN {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Column | sql}}
type AddColumn struct {
	// pos = Add
	// end = Column.end

	Add token.Pos // position of "ADD" keyword

	IfNotExists bool
	Column      *ColumnDef
}

// AddTableConstraint is ADD table_constraint clause in ALTER TABLE.
//
//	ADD {{.TableConstraint}}
type AddTableConstraint struct {
	// pos = Add
	// end = TableConstraint.end

	Add token.Pos // position of "ADD" keyword

	TableConstraint *TableConstraint
}

// AddRowDeletionPolicy is ADD ROW DELETION POLICY clause in ALTER TABLE.
//
//	ADD {{.RowDeletionPolicy | sql}}
type AddRowDeletionPolicy struct {
	// pos = Add
	// end = RowDeletionPolicy.end

	Add token.Pos // position of "ADD" keyword

	RowDeletionPolicy *RowDeletionPolicy
}

// DropColumn is DROP COLUMN clause in ALTER TABLE.
//
//	DROP COLUMN {{.Name | sql}}
type DropColumn struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of  "DROP" keyword

	Name *Ident
}

// DropConstraint is DROP CONSTRAINT clause in ALTER TABLE.
//
//	DROP CONSTRAINT {{.Name | sql}}
type DropConstraint struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of  "DROP" keyword

	Name *Ident
}

// DropRowDeletionPolicy is DROP ROW DELETION POLICY clause in ALTER TABLE.
//
//	DROP ROW DELETION POLICY
type DropRowDeletionPolicy struct {
	// pos = Drop
	// end = Policy + 6

	Drop   token.Pos // position of  "DROP" keyword
	Policy token.Pos // position of  "POLICY" keyword
}

// ReplaceRowDeletionPolicy is REPLACE ROW DELETION POLICY clause in ALTER TABLE.
//
//	REPLACE {{.RowDeletionPolicy}}
type ReplaceRowDeletionPolicy struct {
	// pos = Replace
	// end = RowDeletionPolicy.end

	Replace token.Pos // position of  "REPLACE" keyword

	RowDeletionPolicy *RowDeletionPolicy
}

// SetOnDelete is SET ON DELETE clause in ALTER TABLE.
//
//	SET ON DELETE {{.OnDelete}}
type SetOnDelete struct {
	// pos = Set
	// end = OnDeleteEnd

	Set         token.Pos // position of "SET" keyword
	OnDeleteEnd token.Pos // end position of ON DELETE clause

	OnDelete OnDeleteAction
}

// SetInterleaveIn is SET INTERLEAVE IN clause in ALTER TABLE.
//
//	SET INTERLEAVE IN {{if .Enforced}}PARENT{{end}} {{.TableName | sql}} {{.OnDelete}}
type SetInterleaveIn struct {
	// pos = Set
	// end = OnDeleteEnd || TableName.end

	Set         token.Pos // position of "SET" keyword
	OnDeleteEnd token.Pos // end position of ON DELETE clause

	TableName *Path
	Enforced  bool
	OnDelete  OnDeleteAction // optional
}

// AlterTableSetOptions is SET OPTIONS node in ALTER TABLE.
//
//	SET {{.Options | sql}}
type AlterTableSetOptions struct {
	// pos = Set
	// end = Options.end

	Set     token.Pos
	Options *Options
}

// AlterColumn is ALTER COLUMN clause in ALTER TABLE.
//
//	ALTER COLUMN {{.Name | sql}} {{.Alteration | sql}}
type AlterColumn struct {
	// pos = Alter
	// end = Alteration.end

	Alter token.Pos // position of "ALTER" keyword

	Name       *Ident
	Alteration ColumnAlteration
}

// AlterColumnType is action to change the data type of the column in ALTER COLUMN.
//
//	{{.Type | sql}} {{if .NotNull}}NOT NULL{{end}} {{.DefaultExpr | sqlOpt}} {{.GeneratedExpr | sqlOpt}}
type AlterColumnType struct {
	// pos = Type.pos
	// end = GeneratedExpr.end || DefaultExpr.end || Null + 4 || Type.end

	Type          SchemaType
	Null          token.Pos // position of "NULL" keyword, optional
	NotNull       bool
	DefaultExpr   *ColumnDefaultExpr   // optional, mutually exclusive with GeneratedExpr
	GeneratedExpr *GeneratedColumnExpr // optional, mutually exclusive with DefaultExpr
}

// AlterColumnSetOptions is SET OPTIONS node in ALTER COLUMN.
//
//	SET {{.Options | sql}}
type AlterColumnSetOptions struct {
	// pos = Set
	// end = Options.end

	Set     token.Pos
	Options *Options
}

// AlterColumnSetDefault is SET DEFAULT node in ALTER COLUMN.
//
//	SET {{.DefaultExpr | sql}}
type AlterColumnSetDefault struct {
	// pos = Set
	// end = DefaultExpr.end

	Set         token.Pos
	DefaultExpr *ColumnDefaultExpr
}

// AlterColumnDropDefault is DROP DEFAULT node in ALTER COLUMN
//
//	DROP DEFAULT
type AlterColumnDropDefault struct {
	// pos = Drop
	// end = Default + 7

	Drop    token.Pos
	Default token.Pos
}

// AlterColumnSetOnUpdate is SET ON UPDATE node in ALTER COLUMN.
//
//	SET {{.OnUpdate | sql}}
type AlterColumnSetOnUpdate struct {
	// pos = Set
	// end = OnUpdate.end

	Set      token.Pos
	OnUpdate *OnUpdate
}

// AlterColumnDropOnUpdate is DROP ON UPDATE node in ALTER COLUMN.
//
//	DROP ON UPDATE
type AlterColumnDropOnUpdate struct {
	// pos = Drop
	// end = Update + 6

	Drop   token.Pos
	Update token.Pos // position of "UPDATE" keyword
}

// AlterColumnAlterIdentity is ALTER IDENTITY node in ALTER COLUMN
//
//	ALTER IDENTITY {{.Alteration | sql}}
type AlterColumnAlterIdentity struct {
	// pos = Alter
	// end = Alteration.end

	Alter      token.Pos
	Alteration IdentityAlteration
}

// RestartCounterWith is RESTART COUNTER WITH node.
//
//	RESTART COUNTER WITH {{.Counter | sql}}
type RestartCounterWith struct {
	// pos = Restart
	// end = Counter.end

	Restart token.Pos // position of "RESTART" keyword

	Counter *IntLiteral
}

// SetSkipRange is SET SKIP RANGE node
//
//	SET {{.SkipRange | sql}}
type SetSkipRange struct {
	// pos = Set
	// end = SkipRange.end

	Set       token.Pos
	SkipRange *SkipRange
}

// NoSkipRange is NO SKIP RANGE node.
//
//	NO SKIP RANGE
type NoSkipRange struct {
	// pos = No
	// end = Range + 5

	No, Range token.Pos
}

// SetNoSkipRange is SET NO SKIP RANGE node.
//
//	SET {{.NoSkipRange | sql}}
type SetNoSkipRange struct {
	// pos = Set
	// end = NoSkipRange.end

	Set         token.Pos
	NoSkipRange *NoSkipRange
}

// DropTable is DROP TABLE statement node.
//
//	DROP TABLE {{if .IfExists}}IF NOT EXISTS{{end}} {{.Name | sql}}
type DropTable struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	IfExists bool
	Name     *Path
}

// RenameTable is RENAME TABLE statement node.
//
//	RENAME TABLE {{.Tos | sqlJoin ", "}}
type RenameTable struct {
	// pos = Rename
	// end = Tos[$].end

	Rename token.Pos // position of "RENAME" pseudo keyword

	Tos []*RenameTableTo // len(Tos) > 0
}

// RenameTableTo is old TO new node in RENAME TABLE statement.
//
//	{{.Old | sql}} TO {{.New | sql}}
type RenameTableTo struct {
	// pos = Old.pos
	// end = New.end

	Old *Ident
	New *Ident
}

// CreateIndex is CREATE INDEX statement node.
//
//	CREATE
//	  {{if .Unique}}UNIQUE{{end}}
//	  {{if .NullFiltered}}NULL_FILTERED{{end}}
//	INDEX {{if .IfExists}}IF NOT EXISTS{{end}} {{.Name | sql}} ON {{.TableName | sql}} (
//	  {{.Keys | sqlJoin ","}}
//	)
//	{{.Storing | sqlOpt}}
//	{{.Where | sqlOpt}}
//	{{.InterleaveIn | sqlOpt}}
//	{{.Options | sqlOpt}}
type CreateIndex struct {
	// pos = Create
	// end = (Options ?? InterleaveIn ?? Where ?? Storing).end || Rparen + 1

	Create token.Pos // position of "CREATE" keyword
	Rparen token.Pos // position of ")"

	Unique       bool
	NullFiltered bool
	IfNotExists  bool
	Name         *Path
	TableName    *Path
	Keys         []*IndexKey
	Storing      *Storing      // optional
	Where        *Where        // optional
	InterleaveIn *InterleaveIn // optional
	Options      *Options      // optional
}

// CreateVectorIndex is CREATE VECTOR INDEX statement node.
//
//	CREATE VECTOR INDEX {if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}}
//	ON {{.TableName | sql}}(
//	  {{.ColumnName | sql}}{{if .ExtraKeyColumns}},
//	  {{.ExtraKeyColumns | sqlJoin ", "}}{{end}}
//	)
//	{{.Storing | sqlOpt}}
//	{{if .Where}}WHERE {{.Where | sql}}{{end}}
//	{{.Options | sql}}
type CreateVectorIndex struct {
	// pos = Create
	// end = Options.end

	Create token.Pos // position of "CREATE" keyword

	IfNotExists     bool // optional
	Name            *Ident
	TableName       *Ident
	ColumnName      *Ident
	ExtraKeyColumns []*Ident // optional
	Storing         *Storing // optional

	// It only allows `WHERE column_name IS NOT NULL` for now, but we still relax the condition
	// by reusing the `parseWhere` function for sake of it may be extended more conditions in the future.
	//
	// Reference: https://cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language#vector_index_statements
	Where   *Where // optional
	Options *Options
}

// AlterVectorIndex is ALTER VECTOR INDEX statement node.
//
//	ALTER VECTOR INDEX {{.Name | sql}} {{.Alteration | sql}}
type AlterVectorIndex struct {
	// pos = Alter
	// end = Alteration.end

	Alter      token.Pos
	Name       *Path
	Alteration VectorIndexAlteration
}

// VectorIndexSetOptions is SET OPTIONS clause in ALTER VECTOR INDEX.
//
//	SET {{.Options | sql}}
type VectorIndexSetOptions struct {
	// pos = Set
	// end = Options.end

	Set token.Pos // position of "SET" keyword

	Options *Options
}

// VectorIndexRebuild is a REBUILD clause in ALTER VECTOR INDEX.
//
//	REBUILD
type VectorIndexRebuild struct {
	// pos = Rebuild
	// end = Rebuild + 7

	Rebuild token.Pos // position of "REBUILD" keyword
}

// CreateChangeStream is CREATE CHANGE STREAM statement node.
//
//	CREATE CHANGE STREAM {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}} {{.For | sqlOpt}} {{.Options | sqlOpt}}
type CreateChangeStream struct {
	// pos = Create
	// end = (Options ?? For ?? Name).end

	Create token.Pos // position of "CREATE" keyword

	IfNotExists bool
	Name        *Ident
	For         ChangeStreamFor // optional
	Options     *Options        // optional
}

// ChangeStreamForAll is FOR ALL node in CREATE CHANGE STREAM
//
//	FOR ALL
type ChangeStreamForAll struct {
	// pos = For
	// end = All + 3

	For token.Pos // position of "FOR" keyword
	All token.Pos // position of "ALL" keyword
}

// ChangeStreamForTables is FOR tables node in CREATE CHANGE STREAM
//
//	FOR {{.Tables | sqlJoin ","}}
type ChangeStreamForTables struct {
	// pos = For
	// end = Tables[$].end

	For token.Pos // position of "FOR" keyword

	Tables []*ChangeStreamForTable
}

// ChangeStreamForTable table node in CREATE CHANGE STREAM SET FOR
//
//	{{.TableName | sql}}{{if not(.Rparen.Invalid)}}({{.Columns | sqlJoin ","}}){{end}}
type ChangeStreamForTable struct {
	// pos = TableName.pos
	// end = Rparen + 1 || TableName.end

	Rparen token.Pos // position of ")"

	TableName *Ident
	Columns   []*Ident
}

// ChangeStreamSetFor is SET FOR tables node in ALTER CHANGE STREAM
//
//	SET FOR {{.For | sql}}
type ChangeStreamSetFor struct {
	// pos = Set
	// end = For.end

	Set token.Pos // position of "SET" keyword

	For ChangeStreamFor
}

// ChangeStreamDropForAll is DROP FOR ALL node in ALTER CHANGE STREAM
//
//	DROP FOR ALL
type ChangeStreamDropForAll struct {
	// pos = Drop
	// end = All + 3

	Drop token.Pos // position of "DROP" keyword
	All  token.Pos // position of "ALL" keyword
}

// ChangeStreamSetOptions is SET OPTIONS node in ALTER CHANGE STREAM
//
//	SET {{.Options | sql}}
type ChangeStreamSetOptions struct {
	// pos = Set
	// end = Options.end

	Set token.Pos // position of "SET" keyword

	Options *Options
}

// Storing is STORING clause in CREATE INDEX.
//
//	STORING ({{.Columns | sqlJoin ","}})
type Storing struct {
	// pos = Storing
	// end = Rparen + 1

	Storing token.Pos // position of "STORING" keyword
	Rparen  token.Pos // position of ")"

	Columns []*Ident
}

// InterleaveIn is INTERLEAVE IN clause in CREATE INDEX.
//
//	, INTERLEAVE IN {{.TableName | sql}}
type InterleaveIn struct {
	// pos = Comma
	// end = TableName.end

	Comma token.Pos // position of ","

	TableName *Ident
}

// AddStoredColumn is ADD STORED COLUMN clause in ALTER INDEX.
//
//	ADD STORED COLUMN {{.Name | sql}}
type AddStoredColumn struct {
	// pos = Add
	// end = Name.end

	Add token.Pos // position of "ADD" keyword

	Name *Ident
}

// DropStoredColumn is DROP STORED COLUMN clause in ALTER INDEX.
//
//	DROP STORED COLUMN {{.Name | sql}}
type DropStoredColumn struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	Name *Ident
}

// DropIndex is DROP INDEX statement node.
//
//	DROP INDEX {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropIndex struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	IfExists bool
	Name     *Path
}

// DropVectorIndex is DROP VECTOR INDEX statement node.
//
//	DROP VECTOR INDEX {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropVectorIndex struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	IfExists bool
	Name     *Ident
}

// DropSequence is DROP SEQUENCE statement node.
//
//	DROP SEQUENCE {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropSequence struct {
	// pos = Drop
	// end = Name.end

	Drop     token.Pos
	IfExists bool
	Name     *Path
}

// CreateRole is CREATE ROLE statement node.
//
//	CREATE ROLE {{.Name | sql}}
type CreateRole struct {
	// pos = Create
	// end = Name.end

	Create token.Pos // position of "CREATE" keyword

	Name *Ident
}

// DropRole is DROP ROLE statement node.
//
//	DROP ROLE {{.Name | sql}}
type DropRole struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	Name *Ident
}

// DropChangeStream is DROP CHANGE STREAM  statement node.
//
//	DROP CHANGE STREAM {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropChangeStream struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos // position of "DROP" keyword

	IfExists bool
	Name     *Ident
}

// Grant is GRANT statement node.
//
//	GRANT {{.Privilege | sql}} TO ROLE {{.Roles | sqlJoin ","}}
type Grant struct {
	// pos = Grant
	// end = Roles[$].end

	Grant token.Pos // position of "GRANT" keyword

	Privilege Privilege
	Roles     []*Ident
}

// Revoke is REVOKE statement node.
//
//	REVOKE {{.Privilege | sql}} FROM ROLE {{.Roles | sqlJoin ","}}
type Revoke struct {
	// pos = Revoke
	// end = Roles[$].end

	Revoke token.Pos // position of "REVOKE" keyword

	Privilege Privilege // len(Privileges) > 0
	Roles     []*Ident  // len(Roles) > 0
}

// PrivilegeOnTable is ON TABLE privilege node in GRANT and REVOKE.
//
//	{{.Privileges | sqlJoin ","}} ON TABLE {{.Names | sqlJoin ","}}
type PrivilegeOnTable struct {
	// pos = Privileges[0].pos
	// end = Names[$].end

	Privileges []TablePrivilege // len(Privileges) > 0
	Names      []*Path          // len(Names) > 0
}

// PrivilegeOnQueue is ON QUEUE privilege node in GRANT and REVOKE.
//
//	{{.Privileges | sqlJoin ", "}} ON QUEUE {{.Names | sqlJoin ", "}}
type PrivilegeOnQueue struct {
	// pos = Privileges[0].pos
	// end = Names[$].end

	Privileges []TablePrivilege // len(Privileges) > 0
	Names      []*Path          // len(Names) > 0
}

// PrivilegeOnAllTablesInSchema is ON ALL TABLES IN SCHEMA privilege node in GRANT and REVOKE.
//
//	{{.Privileges | sqlJoin ","}} ON ALL TABLES IN SCHEMA {{.Schemas | sqlJoin ", "}}
type PrivilegeOnAllTablesInSchema struct {
	// pos = Privileges[0].pos
	// end = Schemas[$].end

	Privileges []TablePrivilege // len(Privileges) > 0
	Schemas    []*Path          // len(Schemas) > 0
}

// PrivilegeOnSequence is ON SEQUENCE privilege node in GRANT and REVOKE.
//
// Privileges are SELECT and/or UPDATE (no column list).
//
//	{{.Privileges | sqlJoin ", "}} ON SEQUENCE {{.Names | sqlJoin ", "}}
type PrivilegeOnSequence struct {
	// pos = Privileges[0].pos
	// end = Names[$].end

	Privileges []TablePrivilege // SELECT and/or UPDATE only; len(Privileges) > 0
	Names      []*Path          // len(Names) > 0
}

// PrivilegeOnAllSequencesInSchema is ON ALL SEQUENCES IN SCHEMA privilege node in GRANT and REVOKE.
//
// Privileges are SELECT and/or UPDATE (no column list).
//
//	{{.Privileges | sqlJoin ", "}} ON ALL SEQUENCES IN SCHEMA {{.Schemas | sqlJoin ", "}}
type PrivilegeOnAllSequencesInSchema struct {
	// pos = Privileges[0].pos
	// end = Schemas[$].end

	Privileges []TablePrivilege // SELECT and/or UPDATE only; len(Privileges) > 0
	Schemas    []*Path          // len(Schemas) > 0
}

// SelectPrivilege is SELECT ON TABLE privilege node in GRANT and REVOKE.
//
//	SELECT{{if .Columns}}({{.Columns | sqlJoin ","}}){{end}}
type SelectPrivilege struct {
	// pos = Select
	// end = Rparen + 1 || Select + 6

	Select token.Pos // position of "SELECT" keyword
	Rparen token.Pos // position of ")" when len(Columns) > 0

	Columns []*Ident
}

// InsertPrivilege is INSERT ON TABLE privilege node in GRANT and REVOKE.
//
//	INSERT{{if .Columns}}({{.Columns | sqlJoin ","}}){{end}}
type InsertPrivilege struct {
	// pos = Insert
	// end = Rparen + 1 || Insert + 6

	Insert token.Pos // position of "INSERT" keyword
	Rparen token.Pos // position of ")" when len(Columns) > 0

	Columns []*Ident
}

// UpdatePrivilege is UPDATE ON TABLE privilege node in GRANT and REVOKE.
//
//	UPDATE{{if .Columns}}({{.Columns | sqlJoin ","}}){{end}}
type UpdatePrivilege struct {
	// pos = Update
	// end = Rparen + 1 || Update + 6

	Update token.Pos // position of "UPDATE" keyword
	Rparen token.Pos // position of ")" when len(Columns) > 0

	Columns []*Ident
}

// DeletePrivilege is DELETE ON TABLE privilege node in GRANT and REVOKE.
//
//	DELETE
type DeletePrivilege struct {
	// pos = Delete
	// end = Delete + 6

	Delete token.Pos // position of "DELETE" keyword
}

// SelectPrivilegeOnChangeStream is SELECT ON CHANGE STREAM privilege node in GRANT and REVOKE.
//
//	SELECT ON CHANGE STREAM {{.Names | sqlJoin ", "}}
type SelectPrivilegeOnChangeStream struct {
	// pos = Select
	// end = Names[$].end

	Select token.Pos

	Names []*Path // len(Names) > 0
}

// SelectPrivilegeOnAllChangeStreamsInSchema is SELECT ON ALL CHANGE STREAMS IN SCHEMA privilege node in GRANT and REVOKE.
//
//	SELECT ON ALL CHANGE STREAMS IN SCHEMA {{.Schemas | sqlJoin ", "}}
type SelectPrivilegeOnAllChangeStreamsInSchema struct {
	// pos = Select
	// end = Schemas[$].end

	Select token.Pos

	Schemas []*Path // len(Schemas) > 0
}

// SelectPrivilegeOnView is SELECT ON VIEW privilege node in GRANT and REVOKE.
//
//	SELECT ON VIEW {{.Names | sqlJoin ","}}
type SelectPrivilegeOnView struct {
	// pos = Select
	// end = Names[$].end

	Select token.Pos

	Names []*Path // len(Names) > 0
}

// SelectPrivilegeOnAllViewsInSchema is SELECT ON ALL VIEWS IN SCHEMA privilege node in GRANT and REVOKE.
//
//	SELECT ON ALL VIEWS IN SCHEMA {{.Schemas | sqlJoin ", "}}
type SelectPrivilegeOnAllViewsInSchema struct {
	// pos = Select
	// end = Schemas[$].end

	Select token.Pos

	Schemas []*Path // len(Schemas) > 0
}

// ExecutePrivilegeOnTableFunction is EXECUTE ON TABLE FUNCTION privilege node in GRANT and REVOKE.
//
//	EXECUTE ON TABLE FUNCTION {{.Names | sqlJoin ","}}
type ExecutePrivilegeOnTableFunction struct {
	// pos = Execute
	// end = Names[$].end

	Execute token.Pos

	Names []*Path // len(Names) > 0
}

// UsagePrivilegeOnSchema is USAGE ON SCHEMA privilege node in GRANT and REVOKE.
//
//	USAGE ON SCHEMA {{if .Default}}DEFAULT{{else}}{{.Schemas | sqlJoin ", "}}{{end}}
type UsagePrivilegeOnSchema struct {
	// pos = Usage
	// end = Schemas[$].end || Default + 7

	Usage   token.Pos // position of "USAGE" pseudo keyword
	Default token.Pos // position of "DEFAULT" keyword, optional

	Schemas []*Path // len(Schemas) > 0 when Default is not specified
}

// RolePrivilege is ROLE privilege node in GRANT and REVOKE.
//
//	ROLE {{.Names | sqlJoin ","}}
type RolePrivilege struct {
	// pos = Role
	// end = Names[$].end

	Role token.Pos

	Names []*Ident // len(Names) > 0
}

// AlterStatistics is ALTER STATISTICS statement node.
//
//	ALTER STATISTICS {{.Name | sql}} SET {{.Options | sql}}
type AlterStatistics struct {
	// pos = Alter
	// end = Options.end

	Alter token.Pos // position of "ALTER" keyword

	Name    *Ident
	Options *Options
}

// Analyze is ANALYZE statement node.
//
//	ANALYZE
type Analyze struct {
	// pos = Analyze
	// end = Analyze + 7

	Analyze token.Pos // position of "ANALYZE" keyword
}

// FunctionParam is parameter in CREATE FUNCTION.
//
//	{{.Name | sql}} {{.Type | sql}}{{if .DefaultExpr}} DEFAULT {{.DefaultExpr | sql}}{{end}}
type FunctionParam struct {
	// pos = Name.pos
	// end = DefaultExpr.end || Type.end

	Name *Ident
	Type SchemaType

	DefaultExpr Expr // optional
}

// CreateFunction is CREATE FUNCTION statement node.
//
//	CREATE {{if .OrReplace}}OR REPLACE{{end}} FUNCTION {{.Name | sql}}
//	({{.Params | sqlJoin ", "}}){{if .ReturnType}} RETURNS {{.ReturnType | sql}}{{end}}
//	{{if .SqlSecurity}}SQL SECURITY {{.SqlSecurity}}{{end}}
//	{{if .Determinism}}{{.Determinism}}{{end}}
//	{{if .Language}}LANGUAGE {{.Language}}{{end}}
//	{{if .Remote}}REMOTE{{end}}
//	{{if .Options}}OPTIONS ({{.Options | sqlJoin ", "}}){{end}}
//	{{if .Definition}}AS ({{.Definition | sql}}){{end}}
type CreateFunction struct {
	// pos = Create
	// end = RparenAs + 1 || Options.end

	Create   token.Pos
	As       token.Pos // position of "AS", optional
	RparenAs token.Pos // optional

	OrReplace  bool
	Name       *Path
	Params     []*FunctionParam
	ReturnType SchemaType

	SqlSecurity SecurityType // optional
	Determinism Determinism  // optional
	Language    string       // optional
	Remote      bool
	Options     *Options // optional

	Definition Expr // optional
}

// DropFunction is DROP FUNCTION statement node.
//
//	DROP FUNCTION {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropFunction struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos

	IfExists bool
	Name     *Path
}

// CreateModelColumn is a single column definition node in CREATE MODEL.
//
//	{{.Name | sql}} {{.DataType | sql}} {{.Options | sqlOpt}}
type CreateModelColumn struct {
	// pos = Name.pos
	// end = (Options ?? DataType).end

	Name     *Ident
	DataType SchemaType
	Options  *Options // optional
}

// CreateModelInputOutput is INPUT and OUTPUT column list node.
//
//	INPUT ({{.InputColumns | sqlJoin ", "}}) OUTPUT ({{.OutputColumns | sqlJoin ", "}})
type CreateModelInputOutput struct {
	// pos = Input
	// end = Rparen + 1

	Input  token.Pos
	Rparen token.Pos // position of the last ")"

	InputColumns  []*CreateModelColumn
	OutputColumns []*CreateModelColumn
}

// CreateModel is CREATE MODEL statement node.
//
//	CREATE {{if .OrReplace}}OR REPLACE{{end}} MODEL {{if .IfNotExists}}IF NOT EXISTS{{end}} {{.Name | sql}}
//	{{.InputOutput | sqlOpt}}
//	REMOTE
//	{{.Options | sqlOpt}}
type CreateModel struct {
	// pos = Create
	// end = Options.end || Remote + 6

	Create token.Pos // position of "CREATE" keyword
	Remote token.Pos // position of "REMOTE" keyword

	OrReplace   bool
	IfNotExists bool
	Name        *Ident
	InputOutput *CreateModelInputOutput // optional
	Options     *Options                // optional
}

// AlterModel is ALTER MODEL statement node.
//
//	ALTER MODEL {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}} SET {{.Options | sql}}
type AlterModel struct {
	// pos = Alter
	// end = Options.end

	Alter token.Pos

	IfExists bool
	Name     *Ident
	Options  *Options
}

// DropModel is DROP MODEL statement node.
//
//	DROP MODEL {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropModel struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos

	IfExists bool
	Name     *Ident
}

// ================================================================================
//
// Types for Schema
//
// ================================================================================

// ScalarSchemaType is scalar type node in schema.
// It is used for types without size specification.
// STRING and BYTES can also be ScalarSchemaType if they do not have a size specification.
//
//	{{.Name}}
type ScalarSchemaType struct {
	// pos = NamePos
	// end = NamePos + len(Name)

	NamePos token.Pos // position of this name

	Name ScalarTypeName
}

// SizedSchemaType is sized type node in schema.
//
//	{{.Name}}({{if .Max}}MAX{{else}}{{.Size | sql}}{{end}})
type SizedSchemaType struct {
	// pos = NamePos
	// end = Rparen + 1

	NamePos token.Pos // position of this name
	Rparen  token.Pos // position of ")"

	Name ScalarTypeName // StringTypeName or BytesTypeName
	// either Max or Size must be set
	Max  bool
	Size IntValue
}

// ArraySchemaType is array type node in schema.
//
//	ARRAY<{{.Item | sql}}>{{if .NamedArgs}}({{.NamedArgs | sqlJoin ", "}}){{end}}
type ArraySchemaType struct {
	// pos = Array
	// end = Rparen + 1 || Gt + 1

	Array  token.Pos // position of "ARRAY" keyword
	Gt     token.Pos // position of ">"
	Rparen token.Pos // position of ")" when len(NamedArgs) > 0

	Item      SchemaType // ScalarSchemaType or SizedSchemaType or NamedType
	NamedArgs []*NamedArg
}

// ================================================================================
//
// Search Index DDL
//
// ================================================================================

// CreateSearchIndex represents CREATE SEARCH INDEX statement
//
//	CREATE SEARCH INDEX {{.Name | sql}}
//	ON {{.TableName | sql}}
//	({{.TokenListPart | sqlJoin ", "}})
//	{{.Storing | sqlOpt}}
//	{{if .PartitionColumns}}PARTITION BY {{.PartitionColumns  | sqlJoin ", "}}{{end}}
//	{{.OrderBy | sqlOpt}}
//	{{.Where | sqlOpt}}
//	{{.Interleave | sqlOpt}}
//	{{.Options | sqlOpt}}
type CreateSearchIndex struct {
	// pos = Create
	// end = (Options ?? Interleave ?? Where ?? OrderBy ?? PartitionColumns[$] ?? Storing).end || Rparen + 1

	Create token.Pos

	Name             *Path
	TableName        *Path
	TokenListPart    []*Ident
	Rparen           token.Pos     // position of ")" after TokenListPart
	Storing          *Storing      // optional
	PartitionColumns []*Ident      // optional
	OrderBy          *OrderBy      // optional; each item has an *Ident as Expr and no Collate
	Where            *Where        // optional
	Interleave       *InterleaveIn // optional
	Options          *Options      // optional
}

// DropSearchIndex represents DROP SEARCH INDEX statement.
//
//	DROP SEARCH INDEX{{if .IfExists}}IF EXISTS{{end}} {{Name | sql}}
type DropSearchIndex struct {
	// pos = Drop
	// end = Name.end

	Drop     token.Pos
	IfExists bool
	Name     *Path
}

// AlterSearchIndex represents ALTER SEARCH INDEX statement.
//
//	ALTER SEARCH INDEX {{.Name | sql}} {{.IndexAlteration | sql}}
type AlterSearchIndex struct {
	// pos = Alter
	// end = IndexAlteration.end

	Alter           token.Pos
	Name            *Path
	IndexAlteration IndexAlteration
}

// ================================================================================
//
// GQL schema statements
//
// ================================================================================

// PropertyGraphLabelsOrProperties represents labels with properties or a single properties of node or edge.
type PropertyGraphLabelsOrProperties interface {
	Node
	isPropertyGraphLabelsOrProperties()
}

func (PropertyGraphSingleProperties) isPropertyGraphLabelsOrProperties()       {}
func (PropertyGraphLabelAndPropertiesList) isPropertyGraphLabelsOrProperties() {}

// PropertyGraphElementLabel represents a element label definition.
type PropertyGraphElementLabel interface {
	Node
	isPropertyGraphElementLabel()
}

func (PropertyGraphElementLabelLabelName) isPropertyGraphElementLabel()    {}
func (PropertyGraphElementLabelDefaultLabel) isPropertyGraphElementLabel() {}

// PropertyGraphElementKeys represents PropertyGraphNodeElementKey or PropertyGraphEdgeElementKeys.
type PropertyGraphElementKeys interface {
	Node
	isPropertyGraphElementKeys()
}

func (PropertyGraphNodeElementKey) isPropertyGraphElementKeys()  {}
func (PropertyGraphEdgeElementKeys) isPropertyGraphElementKeys() {}

// PropertyGraphElementProperties represents a definition of properties.
// See https://cloud.google.com/spanner/docs/reference/standard-sql/graph-schema-statements#element_table_property_definition.
type PropertyGraphElementProperties interface {
	Node
	isPropertyGraphElementProperties()
}

func (PropertyGraphNoProperties) isPropertyGraphElementProperties()        {}
func (PropertyGraphPropertiesAre) isPropertyGraphElementProperties()       {}
func (PropertyGraphDerivedPropertyList) isPropertyGraphElementProperties() {}

// CreatePropertyGraph is CREATE PROPERTY GRAPH statement node.
//
//	CREATE {{if .OrReplace}}OR REPLACE{{end}} PROPERTY GRAPH
//	{{if .IfNotExists}}IF NOT EXISTS{{end}}
//	{{.Name | sql}}
//	{{.Content | sql}}
//	{{.Options | sqlOpt}}
type CreatePropertyGraph struct {
	// pos = Create
	// end = (Options ?? Content).end

	Create      token.Pos // position of "CREATE" keyword
	OrReplace   bool
	IfNotExists bool
	Name        *Ident
	Content     *PropertyGraphContent
	Options     *Options // optional
}

// PropertyGraphContent represents body of CREATE PROPERTY GRAPH statement.
//
//	NODE TABLES {{.NodeTables | sql}} {{.EdgeTables | sqlOpt}}
type PropertyGraphContent struct {
	// pos = NodeTables.pos
	// end = (EdgeTables ?? NodeTables).end

	NodeTables *PropertyGraphNodeTables
	EdgeTables *PropertyGraphEdgeTables //optional
}

// PropertyGraphNodeTables is NODE TABLES node in CREATE PROPERTY GRAPH statement.
//
//	NODE TABLES {{.Tables | sql}}
type PropertyGraphNodeTables struct {
	// pos = Node
	// end = Tables.end

	Node   token.Pos
	Tables *PropertyGraphElementList
}

// PropertyGraphEdgeTables is EDGE TABLES node in CREATE PROPERTY GRAPH statement.
//
//	EDGE TABLES {{.Tables | sql}}
type PropertyGraphEdgeTables struct {
	// pos = Edge
	// end = Tables.end

	Edge   token.Pos
	Tables *PropertyGraphElementList
}

// PropertyGraphElementList represents element list in NODE TABLES or EDGE TABLES.
//
//	({{.Elements | sqlJoin ", "}})
type PropertyGraphElementList struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos
	Elements       []*PropertyGraphElement
}

// PropertyGraphElement represents a single element in NODE TABLES or EDGE TABLES.
//
//	{{.Name | sql}} {{if .Alias | isnil | not)}}AS {{.Alias | sql}}{{end}}
//	{{.Keys | sqlOpt}} {{.Properties | sqlOpt}}
//	{{.DynamicLabel | sqlOpt}} {{.DynamicProperties | sqlOpt}}
type PropertyGraphElement struct {
	// pos = Name.pos
	// end = (DynamicProperties ?? DynamicLabel ?? Properties ?? Keys ?? Alias ?? Name).end

	Name              *Ident
	Alias             *Ident                          // optional
	Keys              PropertyGraphElementKeys        // optional
	Properties        PropertyGraphLabelsOrProperties // optional
	DynamicLabel      *PropertyGraphDynamicLabel      // optional
	DynamicProperties *PropertyGraphDynamicProperties // optional
}

// PropertyGraphSingleProperties is wrapper node for PropertyGraphElementProperties in PropertyGraphElement.
// It implements PropertyGraphLabelsOrProperties.
//
//	{{.Properties | sql}}
type PropertyGraphSingleProperties struct {
	// pos = Properties.pos
	// end = Properties.end

	Properties PropertyGraphElementProperties
}

// PropertyGraphLabelAndPropertiesList represents whitespace-separated list of PropertyGraphLabelAndProperties.
// It implements PropertyGraphLabelsOrProperties.
//
//	{{.LabelAndProperties | sqlJoin " "}}
type PropertyGraphLabelAndPropertiesList struct {
	// pos = LabelAndProperties[0].pos
	// end = LabelAndProperties[$].end

	LabelAndProperties []*PropertyGraphLabelAndProperties // len(LabelAndProperties) > 0
}

// PropertyGraphLabelAndProperties represents label and properties definition for a single label.
//
//	{{.Label | sql}} {{.Properties | sqlOpt}}
type PropertyGraphLabelAndProperties struct {
	// pos = Label.pos
	// end = (Properties ?? Label).end

	Label      PropertyGraphElementLabel
	Properties PropertyGraphElementProperties // optional
}

// PropertyGraphElementLabelLabelName represents LABEL label_name node.
//
//	LABEL {{.Name | sql}}
type PropertyGraphElementLabelLabelName struct {
	// pos = Label
	// end = Name.end

	Label token.Pos
	Name  *Ident
}

// PropertyGraphElementLabelDefaultLabel represents DEFAULT LABEL node.
//
//	DEFAULT LABEL {{.Options | sqlOpt}}
type PropertyGraphElementLabelDefaultLabel struct {
	// pos = Default
	// end = Options.end || Label + 5

	Default token.Pos
	Label   token.Pos
	Options *Options // optional
}

// PropertyGraphNodeElementKey is a wrapper of PropertyGraphElementKey to implement PropertyGraphElementKeys
// without deeper AST hierarchy.
//
//	{{.Key | sql}}
type PropertyGraphNodeElementKey struct {
	// pos = Key.pos
	// end = Key.end

	Key *PropertyGraphElementKey
}

// PropertyGraphEdgeElementKeys represents PropertyGraphSourceKey and PropertyGraphDestinationKey with optional PropertyGraphElementKey.
//
//	{{.Element | sqlOpt}} {{.Source | sql}} {{.Destination | sql}}
type PropertyGraphEdgeElementKeys struct {
	// pos = (Element ?? Source).pos
	// end = Destination.end

	Element     *PropertyGraphElementKey // optional
	Source      *PropertyGraphSourceKey
	Destination *PropertyGraphDestinationKey
}

// PropertyGraphElementKey represents the key that identifies the node or edge element.
//
//	KEY {{.Keys | sql}}
type PropertyGraphElementKey struct {
	// pos = Key
	// end = Keys.end

	Key  token.Pos
	Keys *PropertyGraphColumnNameList
}

// PropertyGraphSourceKey represents the key for the source node of the edge.
//
//	SOURCE KEY {{.Keys | sql}}
//	REFERENCES {{.ElementReference | sql}} {{.ReferenceColumns | sqlOpt}}
type PropertyGraphSourceKey struct {
	// pos = Source
	// end = (ReferenceColumns ?? ElementReference).end

	Source           token.Pos
	Keys             *PropertyGraphColumnNameList
	ElementReference *Ident
	ReferenceColumns *PropertyGraphColumnNameList // optional
}

// PropertyGraphDestinationKey represents the key for the destination node of the edge.
//
//	DESTINATION KEY {{.Keys | sql}}
//	REFERENCES {{.ElementReference | sql}} {{.ReferenceColumns | sqlOpt}}
type PropertyGraphDestinationKey struct {
	// pos = Destination
	// end = (ReferenceColumns ?? ElementReference).end

	Destination      token.Pos
	Keys             *PropertyGraphColumnNameList
	ElementReference *Ident
	ReferenceColumns *PropertyGraphColumnNameList // optional
}

// PropertyGraphColumnNameList represents one or more columns to assign to a key.
//
//	({{.ColumnNameList | sqlJoin ", "}})
type PropertyGraphColumnNameList struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos

	ColumnNameList []*Ident
}

// PropertyGraphNoProperties represents the element doesn't have properties.
//
//	NO PROPERTIES
type PropertyGraphNoProperties struct {
	// pos = No
	// end = Properties + 10

	No, Properties token.Pos // position of "NO" and "PROPERTIES"
}

// PropertyGraphPropertiesAre defines which columns to include as element properties.
//
//	PROPERTIES ARE ALL COLUMNS{{if .ExceptColumns | isnil | not}} EXCEPT {{.ExceptColumns | sql}}{{end}}
type PropertyGraphPropertiesAre struct {
	// pos = Properties
	// end = ExceptColumns.end || Columns + 7

	Properties token.Pos // position of "PROPERTIES"
	Columns    token.Pos // position of "COLUMNS"

	ExceptColumns *PropertyGraphColumnNameList // optional
}

// PropertyGraphDerivedPropertyList represents a list of PropertyGraphDerivedProperty.
// NOTE: In current syntax reference, "(" and ")" are missing.
//
//	PROPERTIES ({{.DerivedProperties | sqlJoin ", "}})
type PropertyGraphDerivedPropertyList struct {
	// pos = Properties
	// end = Rparen

	Properties        token.Pos                       // position of "PROPERTIES"
	Rparen            token.Pos                       // position of ")"
	DerivedProperties []*PropertyGraphDerivedProperty // len(DerivedProperties) > 0
}

// PropertyGraphDerivedProperty represents an expression that defines a property and can optionally reference the input table columns.
//
//	{{.Expr | sql}} {{if .Alias}}AS {{.Alias | sql}}{{end}}
//	{{.Options | sqlOpt}}
type PropertyGraphDerivedProperty struct {
	// pos = Expr.pos
	// end = (Options ?? Alias ?? Expr).end

	Expr    Expr
	Alias   *Ident   // optional
	Options *Options // optional
}

// DynamicLabel represents DYNAMIC LABEL clause in CREATE PROPERTY GRAPH statement.
//
//	DYNAMIC LABEL ({{.ColumnName | sql}})
type PropertyGraphDynamicLabel struct {
	// pos = Dynamic
	// end = Rparen + 1

	Dynamic token.Pos // position of "DYNAMIC"
	Rparen  token.Pos // position of ")"

	ColumnName *Ident
}

// DynamicProperties represents DYNAMIC PROPERTIES clause in CREATE PROPERTY GRAPH statement.
//
//	DYNAMIC PROPERTIES ({{.ColumnName | sql}})
type PropertyGraphDynamicProperties struct {
	// pos = Dynamic
	// end = Rparen + 1

	Dynamic token.Pos // position of "DYNAMIC"
	Rparen  token.Pos // position of ")"

	ColumnName *Ident
}

// DropPropertyGraph is DROP PROPERTY GRAPH statement node.
//
//	DROP PROPERTY GRAPH {{if .IfExists}}IF EXISTS{{end}} {{.Name | sql}}
type DropPropertyGraph struct {
	// pos = Drop
	// end = Name.end

	Drop token.Pos

	IfExists bool
	Name     *Ident
}

// ================================================================================
//
// DML
//
// ================================================================================

// WithAction is WITH ACTION clause in ThenReturn.
//
//	WITH ACTION {{.Alias | sqlOpt}}
type WithAction struct {
	// pos = With
	// end = Alias.end || Action + 6

	With   token.Pos // position of "WITH" keyword
	Action token.Pos // position of "ACTION" keyword

	Alias *AsAlias // optional
}

// ThenReturn is THEN RETURN clause in DML.
//
//	THEN RETURN {{.WithAction | sqlOpt}} {{.Items | sqlJoin ", "}}
type ThenReturn struct {
	// pos = Then
	// end = Items[$].end

	Then token.Pos // position of "THEN" keyword

	WithAction *WithAction // optional
	Items      []SelectItem
}

// AssertRowsModified is ASSERT_ROWS_MODIFIED clause in DML.
//
//	ASSERT_ROWS_MODIFIED {{.NumRows | sql}}
type AssertRowsModified struct {
	// pos = Assert
	// end = NumRows.end

	Assert token.Pos // position of "ASSERT_ROWS_MODIFIED" keyword

	NumRows Expr
}

// Insert is INSERT statement node.
//
//	{{.Hint | sqlOpt}}
//	INSERT {{if not .Or.Invalid}}OR{{end}} {{.InsertOrType}} INTO {{.TableName | sql}}{{.TableHint | sqlOpt}} {{.As | sqlOpt}} ({{.Columns | sqlJoin ","}}) {{.Input | sql}}
//	{{.OnConflict | sqlOpt}}
//	{{.AssertRowsModified | sqlOpt}}
//	{{.ThenReturn | sqlOpt}}
type Insert struct {
	// pos = Hint.pos || Insert
	// end = (ThenReturn ?? AssertRowsModified ?? OnConflict ?? Input).end

	Insert token.Pos // position of "INSERT" keyword
	Or     token.Pos // position of "OR" keyword, optional

	InsertOrType InsertOrType

	Hint               *Hint // optional
	TableName          *Path
	TableHint          *Hint    // optional
	As                 *AsAlias // optional
	Columns            []*Ident // optional when nested
	Input              InsertInput
	OnConflict         *OnConflict         // optional
	AssertRowsModified *AssertRowsModified // optional
	ThenReturn         *ThenReturn         // optional
}

// ValuesInput is VALUES clause in INSERT.
//
//	VALUES {{.Rows | sqlJoin ","}}
type ValuesInput struct {
	// pos = Values
	// end = Rows[$].end

	Values token.Pos // position of "VALUES" keyword

	Rows []*ValuesRow
}

// ValuesRow is row values of VALUES clause.
//
//	({{.Exprs | sqlJoin ","}})
type ValuesRow struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(" and ")"

	Exprs []*DefaultExpr
}

// DefaultExpr is DEFAULT or Expr.
//
//	{{if .Default}}DEFAULT{{else}}{{.Expr | sql}}{{end}}
type DefaultExpr struct {
	// pos = DefaultPos || Expr.pos
	// end = DefaultPos + 7 || Expr.end

	DefaultPos token.Pos // position of "DEFAULT"

	Default bool
	Expr    Expr
}

// SubQueryInput is query clause in INSERT.
//
//	{{.Query | sql}}
type SubQueryInput struct {
	// pos = Query.pos
	// end = Query.end

	Query QueryExpr
}

// OnConflict is ON CONFLICT clause in INSERT.
//
//	ON CONFLICT {{.ConflictTarget | sqlOpt}} {{.ConflictAction | sql}}
type OnConflict struct {
	// pos = On
	// end = ConflictAction.end

	On token.Pos // position of "ON" keyword

	ConflictTarget ConflictTarget // optional
	ConflictAction ConflictAction
}

// ConflictTargetColumns is column list form of conflict target.
//
//	({{.Columns | sqlJoin ", "}})
type ConflictTargetColumns struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen token.Pos // position of "("
	Rparen token.Pos // position of ")"

	Columns []*Ident
}

// ConflictTargetOnConstraint is ON UNIQUE CONSTRAINT form of conflict target.
//
//	ON UNIQUE CONSTRAINT {{.Name | sql}}
type ConflictTargetOnConstraint struct {
	// pos = On
	// end = Name.end

	On token.Pos // position of "ON" keyword

	Name *Ident
}

// ConflictActionDoNothing is DO NOTHING conflict action.
//
//	DO NOTHING
type ConflictActionDoNothing struct {
	// pos = Do
	// end = Nothing + 7

	Do      token.Pos // position of "DO" keyword
	Nothing token.Pos // position of "NOTHING" keyword
}

// ConflictActionDoUpdate is DO UPDATE SET conflict action.
//
//	DO UPDATE SET {{.UpdateItems | sqlJoin ", "}} {{.Where | sqlOpt}}
type ConflictActionDoUpdate struct {
	// pos = Do
	// end = (Where ?? UpdateItems[$]).end

	Do token.Pos // position of "DO" keyword

	UpdateItems []UpdateItem
	Where       *Where // optional
}

// Delete is DELETE statement.
//
//	{{.Hint | sqlOpt}}
//	DELETE FROM {{.TableName | sql}}{{.TableHint | sqlOpt}} {{.As | sqlOpt}} {{.Where | sql}}
//	{{.AssertRowsModified | sqlOpt}}
//	{{.ThenReturn | sqlOpt}}
type Delete struct {
	// pos = Hint.pos || Delete
	// end = (ThenReturn ?? AssertRowsModified ?? Where).end

	Delete token.Pos // position of "DELETE" keyword

	Hint               *Hint // optional
	TableName          *Path
	TableHint          *Hint    // optional
	As                 *AsAlias // optional
	Where              *Where
	AssertRowsModified *AssertRowsModified // optional
	ThenReturn         *ThenReturn         // optional
}

// Update is UPDATE statement.
//
//	{{.Hint | sqlOpt}}
//	UPDATE {{.TableName | sql}}{{.TableHint | sqlOpt}} {{.As | sqlOpt}}
//	SET {{.Updates | sqlJoin ","}} {{.Where | sql}}
//	{{.ThenReturn | sqlOpt}}
type Update struct {
	// pos = Hint.pos || Update
	// end = (ThenReturn ?? Where).end

	Update token.Pos // position of "UPDATE" keyword

	Hint       *Hint // optional
	TableName  *Path
	TableHint  *Hint        // optional
	As         *AsAlias     // optional
	Updates    []UpdateItem // len(Updates) > 0
	Where      *Where
	ThenReturn *ThenReturn // optional
}

// UpdateItemDML is nested update UpdateItem node in UPDATE statement.
//
//	({{.DML | sql}})
type UpdateItemDML struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos // position of "(", ")"
	DML            DML
}

// UpdateItemSetValue is assignment style UpdateItem node in UPDATE statement .
//
//	{{.Path | sqlJoin "."}} = {{.DefaultExpr | sql}}
type UpdateItemSetValue struct {
	// pos = Path[0].pos
	// end = DefaultExpr.end

	Path        []*Ident // len(Path) > 0
	DefaultExpr *DefaultExpr
}

// ================================================================================
//
// Procedural language
//
// ================================================================================

// Call is CALL statement.
//
//	CALL {{.Name | sql}}({{.Args | sqlJoin ", "}})
type Call struct {
	// pos = Call
	// end = Rparen +1

	Call   token.Pos
	Rparen token.Pos

	Name *Path
	Args []TVFArg // len(Args) > 0
}

// ================================================================================
//
// GQL
//
// ================================================================================

// GQLLinearQueryStatement represents a linear query statement.
type GQLLinearQueryStatement interface {
	Node
	isGQLLinearQueryStatement()
}

func (GQLSimpleLinearQueryStatement) isGQLLinearQueryStatement()   {}
func (GQLCompoundLinearQueryStatement) isGQLLinearQueryStatement() {}
func (BadGQLLinearQueryStatement) isGQLLinearQueryStatement()      {}

// GQLPrimitiveQueryStatement represents a primitive query statement.
type GQLPrimitiveQueryStatement interface {
	Node
	isGQLPrimitiveQueryStatement()
}

func (GQLMatch) isGQLPrimitiveQueryStatement()                      {}
func (GQLReturn) isGQLPrimitiveQueryStatement()                     {}
func (GQLWith) isGQLPrimitiveQueryStatement()                       {}
func (GQLFilter) isGQLPrimitiveQueryStatement()                     {}
func (GQLFor) isGQLPrimitiveQueryStatement()                        {}
func (GQLLet) isGQLPrimitiveQueryStatement()                        {}
func (GQLOrderBy) isGQLPrimitiveQueryStatement()                    {}
func (GQLLimit) isGQLPrimitiveQueryStatement()                      {}
func (GQLOffset) isGQLPrimitiveQueryStatement()                     {}
func (BadGQLPrimitiveQueryStatement) isGQLPrimitiveQueryStatement() {}

// GraphTableQuery represents a query body in a GRAPH_TABLE operator.
type GraphTableQuery interface {
	Node
	isGraphTableQuery()
}

func (GQLMultiLinearQueryStatement) isGraphTableQuery() {}
func (GraphTableMatch) isGraphTableQuery()              {}

// GraphTableExpr represents GRAPH_TABLE operator in SQL.
//
//	GRAPH_TABLE({{.GraphName | sql}} {{.Query | sql}}) {{.As | sqlOpt}} {{.Sample | sqlOpt}}
type GraphTableExpr struct {
	// pos = GraphTable
	// end = (Sample ?? As).end || Rparen + 1

	GraphTable token.Pos // position of "GRAPH_TABLE"
	Rparen     token.Pos // position of ")"

	GraphName *Path
	Query     GraphTableQuery
	As        *AsAlias     // optional
	Sample    *TableSample // optional
}

// GraphTableMatch represents the SQL/PGQ form of a GRAPH_TABLE query.
//
//	{{.Match | sql}} {{.Columns | sqlOpt}}
type GraphTableMatch struct {
	// pos = Match.pos
	// end = (Columns ?? Match).end

	Match   *GQLMatch
	Columns *GraphTableColumns // optional
}

// GraphTableColumns is a COLUMNS shape clause in a GRAPH_TABLE query.
//
//	COLUMNS({{.Items | sqlJoin ", "}})
type GraphTableColumns struct {
	// pos = Columns
	// end = Rparen + 1

	Columns token.Pos // position of "COLUMNS"
	Rparen  token.Pos // position of ")"

	Items []SelectItem // len(Items) > 0
}

// GQLGraphQuery is a top-level GQL query.
//
//	{{.Hint | sqlOpt}} {{.GraphClause | sql}} {{.Query | sql}}
type GQLGraphQuery struct {
	// pos = (Hint ?? GraphClause).pos
	// end = Query.end

	Hint        *Hint
	GraphClause *GQLGraphClause

	Query *GQLMultiLinearQueryStatement
}

// GQLGraphClause is a GRAPH clause in GQL.
//
//	GRAPH {{.PropertyGraphName | sql}}
type GQLGraphClause struct {
	// pos = Graph
	// end = PropertyGraphName.end

	Graph             token.Pos
	PropertyGraphName *Path
}

// GQLMultiLinearQueryStatement is a list of linear query statements chained with NEXT.
//
//	{{.Statements | sqlJoin " NEXT "}}
type GQLMultiLinearQueryStatement struct {
	// pos = Statements[0].pos
	// end = Statements[$].end

	Statements []GQLLinearQueryStatement // len(Statements) > 0
}

// BadGQLLinearQueryStatement is a bad GQLLinearQueryStatement node.
//
//	{{.BadNode | sql}}
type BadGQLLinearQueryStatement struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// GQLSimpleLinearQueryStatement is a list of primitive query statements that ends with RETURN.
//
//	{{.Statements | sqlJoin " "}}
type GQLSimpleLinearQueryStatement struct {
	// pos = Statements[0].pos
	// end = Statements[$].end

	Statements []GQLPrimitiveQueryStatement // len(Statements) > 0
}

// GQLCompoundLinearQueryStatement represents a list of linear query statements composited with the set operators.
//
//	{{.Statements | sqlJoin (printf " %s %s " .Op .AllOrDistinct)}}
type GQLCompoundLinearQueryStatement struct {
	// pos = Statements[0].pos
	// end = Statements[$].end

	Op            SetOp
	AllOrDistinct AllOrDistinct
	Statements    []GQLLinearQueryStatement // len(Statements) >= 2
}

// BadGQLPrimitiveQueryStatement is a bad GQLPrimitiveQueryStatement node.
//
//	{{.BadNode | sql}}
type BadGQLPrimitiveQueryStatement struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// GQLReturn is a RETURN statement in GQL.
//
//	RETURN {{.AllOrDistinct | sqlOpt}} {{.Items | sqlJoin ", "}} {{.GroupBy | sqlOpt}} {{.OrderBy | sqlOpt}} {{.Offset | sqlOpt}} {{.Limit | sqlOpt}}
type GQLReturn struct {
	// pos = Return
	// end = (Limit ?? Offset ?? OrderBy ?? GroupBy ?? Items[$]).end

	Return        token.Pos
	AllOrDistinct AllOrDistinct
	Items         []*GQLReturnItem // len(Items) > 0
	GroupBy       *GroupBy
	OrderBy       *GQLOrderBy
	Offset        *GQLOffset
	Limit         *GQLLimit
}

// GQLReturnItem is an item in a RETURN or WITH statement.
//
//	{{if .Star}}*{{"\n"}}{{else}}{{.Expr | sql}}{{if .Alias}} AS {{.Alias | sql}}{{end}}{{end}}
type GQLReturnItem struct {
	// pos = Star || Expr.pos
	// end = Star + 1 || (Alias ?? Expr).end

	Star  token.Pos // position of "*", optional
	Expr  Expr      // optional
	Alias *AsAlias  // optional
}

// GQLWith is a WITH statement in GQL.
//
//	WITH {{.AllOrDistinct | sqlOpt}} {{.Items | sqlJoin ", "}} {{.GroupBy | sqlOpt}}
type GQLWith struct {
	// pos = With
	// end = (GroupBy ?? Items[$]).end

	With          token.Pos // position of "WITH" keyword
	AllOrDistinct AllOrDistinct
	Items         []*GQLReturnItem // len(Items) > 0
	GroupBy       *GroupBy
}

// GQLFilter is a FILTER statement in GQL.
//
//	FILTER {{.Where | sqlOpt}} {{.Expr | sql}}
type GQLFilter struct {
	// pos = Filter || Where
	// end = Expr.end

	Filter token.Pos // position of "FILTER" keyword, optional
	Where  token.Pos // position of "WHERE" keyword, optional
	Expr   Expr
}

// GQLFor is a FOR statement in GQL.
//
//	FOR {{.Ident | sql}} IN {{.Expr | sql}} {{.WithOffset | sqlOpt}}
type GQLFor struct {
	// pos = For
	// end = (WithOffset ?? Expr).end

	For   token.Pos
	Ident *Ident
	Expr  Expr

	WithOffset *WithOffset // optional
}

// GQLLet is a LET statement in GQL.
//
//	LET {{.Items | sqlJoin ", "}}
type GQLLet struct {
	// pos = Let
	// end = Items[$].end

	Let   token.Pos
	Items []*GQLLetItem // len(Items) > 0
}

// GQLLetItem is an item in a LET statement.
//
//	{{.Ident | sql}} = {{.Expr | sql}}
type GQLLetItem struct {
	// pos = Ident.pos
	// end = Expr.end

	Ident *Ident
	Expr  Expr
}

// GQLOrderBy is an ORDER BY statement in GQL.
//
//	ORDER BY {{.Items | sqlJoin ", "}}
type GQLOrderBy struct {
	// pos = Order
	// end = Items[$].end

	Order token.Pos
	Items []*GQLOrderByItem // len(Items) > 0
}

// GQLLimit is a LIMIT statement in GQL.
//
//	LIMIT {{.Limit | sql}}
type GQLLimit struct {
	// pos = LimitPos
	// end = Limit.end

	LimitPos token.Pos // position of "LIMIT"
	Limit    IntValue
}

// GQLOffset is an OFFSET or SKIP statement in GQL.
//
//	{{.Keyword}} {{.Offset | sql}}
type GQLOffset struct {
	// pos = OffsetPos
	// end = Offset.end

	OffsetPos token.Pos // position of "OFFSET" or "SKIP"
	Keyword   string    // "OFFSET" or "SKIP"
	Offset    IntValue
}

// GQLOrderByItem is expression node in GQL ORDER BY clause list.
//
//	{{.Expr | sql}} {{.Collate | sqlOpt}} {{.Direction}}
type GQLOrderByItem struct {
	// pos = Expr.pos
	// end = DirEnd || Collate.end || Expr.end

	DirEnd token.Pos // end position of Dir

	Expr    Expr
	Collate *Collate  // optional
	Dir     Direction // optional
}

// ================================================================================
//
// GQL patterns
//
// ================================================================================

// GQLGraphPatternNode represents a graph pattern or a recovered bad graph pattern.
type GQLGraphPatternNode interface {
	Node
	isGQLGraphPatternNode()
}

func (GQLGraphPattern) isGQLGraphPatternNode()    {}
func (BadGQLGraphPattern) isGQLGraphPatternNode() {}

// GQLMatch represents a MATCH statement in GQL.
//
//	{{if .Optional.Invalid | not}}OPTIONAL {{end}}MATCH{{if .Hint}} {{.Hint | sql}}{{end}} {{.Pattern | sql}}
type GQLMatch struct {
	// pos = Optional || Match
	// end = Pattern.end

	Optional token.Pos // position of "OPTIONAL", optional
	Match    token.Pos // position of "MATCH"
	Hint     *Hint     // optional
	// Pattern is always a valid graph pattern. A malformed pattern inside MATCH
	// is recovered at the GQL linear-query-statement boundary instead.
	Pattern *GQLGraphPattern
}

// GQLGraphPattern represents a graph pattern in GQL.
//
//	{{.Paths | sqlJoin ", "}}{{if .Where}} {{.Where | sql}}{{end}}
type GQLGraphPattern struct {
	// pos = Paths[0].pos
	// end = (Where ?? Paths[$]).end

	Paths []*GQLTopLevelPathPattern // len(Paths) > 0
	Where *Where                    // optional
}

// BadGQLGraphPattern is a bad GQLGraphPattern node.
//
//	{{.BadNode | sql}}
type BadGQLGraphPattern struct {
	// pos = BadNode.pos
	// end = BadNode.end

	BadNode *BadNode
}

// GQLTopLevelPathPattern represents a top-level path pattern in GQL.
//
//	{{.Hint | sqlOpt}}{{if .Variable}}{{.Variable | sql}} = {{end}}{{.SearchPrefix | sqlOpt}}{{.Mode | sqlOpt}}{{.Path | sql}}
type GQLTopLevelPathPattern struct {
	// pos = (Hint ?? Variable ?? SearchPrefix ?? Mode ?? Path).pos
	// end = Path.end

	Hint         *Hint                // optional
	Variable     *Ident               // optional
	SearchPrefix *GQLPathSearchPrefix // optional
	Mode         *GQLPathModeClause   // optional
	Path         *GQLPathPattern
}

// GQLPathSearchPrefix represents a path search prefix in GQL.
//
//	{{.Prefix}}{{if .Count}} {{.Count | sql}}{{end}}
type GQLPathSearchPrefix struct {
	// pos = StartPos
	// end = Count.end || EndPos

	StartPos token.Pos
	EndPos   token.Pos

	Prefix GQLSearchPrefix
	// Count is required for SHORTEST and CHEAPEST, optional for ANY, and absent
	// for the other prefixes.
	Count IntValue
}

// GQLPathModeClause represents a path mode clause in GQL.
//
//	{{.Mode}}{{if .Suffix}} {{.Suffix}}{{end}}
type GQLPathModeClause struct {
	// pos = StartPos
	// end = EndPos

	StartPos token.Pos
	EndPos   token.Pos

	Mode   GQLPathMode
	Suffix GQLPathModeSuffix // optional PATH or PATHS spelling
}

// GQLPathPattern represents a sequence of path terms in GQL.
//
//	{{.Terms | sqlJoin ""}}
type GQLPathPattern struct {
	// pos = Terms[0].pos
	// end = Terms[$].end

	Terms []*GQLPathTerm // len(Terms) > 0
}

// GQLPathPrimary represents a path primary in GQL: a node, edge, or subpath pattern.
type GQLPathPrimary interface {
	Node
	isGQLPathPrimary()
}

func (GQLSubpathPattern) isGQLPathPrimary() {}
func (GQLNodePattern) isGQLPathPrimary()    {}
func (GQLEdgePattern) isGQLPathPrimary()    {}

// GQLQuantifier represents a path quantifier in GQL.
type GQLQuantifier interface {
	Node
	isGQLQuantifier()
}

func (GQLSymbolQuantifier) isGQLQuantifier()  {}
func (GQLFixedQuantifier) isGQLQuantifier()   {}
func (GQLBoundedQuantifier) isGQLQuantifier() {}

// GQLPathTerm represents a path term with optional hint and quantifier in GQL.
//
//	{{.Hint | sqlOpt}}{{.Primary | sql}}{{.Quantifier | sqlOpt}}
type GQLPathTerm struct {
	// pos = (Hint ?? Primary).pos
	// end = (Quantifier ?? Primary).end

	Hint       *Hint          // optional; syntactically precedes and attaches to the following path term
	Primary    GQLPathPrimary // GQLNodePattern, GQLEdgePattern, or GQLSubpathPattern
	Quantifier GQLQuantifier  // optional
}

// GQLSubpathPattern represents a subpath pattern in GQL.
//
//	({{.Hint | sqlOpt}}{{.Mode | sqlOpt}}{{.Path | sql}}{{.Where | sqlOpt}})
type GQLSubpathPattern struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos
	Hint           *Hint              // optional
	Mode           *GQLPathModeClause // optional
	Path           *GQLPathPattern
	Where          *Where // optional
}

// GQLNodePattern represents a node pattern in GQL.
//
//	({{.Pattern | sql}})
type GQLNodePattern struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos
	Pattern        *GQLElementPatternFiller
}

// GQLEdgePattern represents an edge pattern in GQL.
//
//	{{if eq .Direction "LEFT"}}<{{end}}
//	{{if .Filler}}-[{{.Filler | sql}}]-{{else}}-{{end}}
//	{{if eq .Direction "RIGHT"}}>{{end}}
type GQLEdgePattern struct {
	// pos = StartPos
	// end = EndPos

	StartPos token.Pos
	EndPos   token.Pos

	Direction GQLEdgeDirection
	Filler    *GQLElementPatternFiller // optional
}

// GQLElementPatternFiller represents a node or edge element pattern filler in GQL.
//
//	{{.Hint | sqlOpt}}{{.Variable | sqlOpt}}{{.Label | sqlOpt}}{{.Properties | sqlOpt}}{{.Where | sqlOpt}}{{.Cost | sqlOpt}}
//
// SQL() inserts a space before an IS label when a variable is present (":label" needs no space).
type GQLElementPatternFiller struct {
	// pos = (Hint ?? Variable ?? Label ?? Properties ?? Where ?? Cost).pos || EmptyPos
	// end = (Cost ?? Where ?? Properties ?? Label ?? Variable ?? Hint).end || EmptyPos + 1

	// EmptyPos is the position between brackets/parens when the filler has no content (e.g. -[]- or ()).
	// It must be InvalidPos when any content field is set. End uses EmptyPos+1 so the empty
	// filler has a non-empty [pos,end) range required by position checks.
	EmptyPos token.Pos

	Hint       *Hint           // optional
	Variable   *Ident          // optional
	Label      *GQLLabelFilter // optional
	Properties *GQLProperties  // optional
	Where      *Where          // optional
	Cost       Expr            // optional
}

// GQLLabelExpression represents a label expression in GQL.
type GQLLabelExpression interface {
	Node
	isGQLLabelExpression()
}

func (GQLNameLabel) isGQLLabelExpression()       {}
func (GQLWildcardLabel) isGQLLabelExpression()   {}
func (GQLLabelBinaryExpr) isGQLLabelExpression() {}
func (GQLLabelUnaryExpr) isGQLLabelExpression()  {}
func (GQLLabelParenExpr) isGQLLabelExpression()  {}

// IsLabeledExpr is IS LABELED expression node.
//
//	{{.Left | sql}} IS {{if .Not}}NOT {{end}}LABELED {{.Label | sql}}
type IsLabeledExpr struct {
	// pos = Left.pos
	// end = Label.end

	Not   bool
	Left  Expr
	Label GQLLabelExpression
}

// GQLLabelFilter represents a label filter in GQL.
//
//	{{if .Colon.Invalid}}IS {{else}}:{{end}}{{.Expr | sql}}
type GQLLabelFilter struct {
	// pos = Is || Colon
	// end = Expr.end

	// Is and Colon are mutually exclusive, but one must be valid.
	Is    token.Pos // position of "IS", optional
	Colon token.Pos // optional
	Expr  GQLLabelExpression
}

// GQLNameLabel represents a label name in GQL.
//
//	{{.Name | sql}}
type GQLNameLabel struct {
	// pos = Name.pos
	// end = Name.end

	Name *Ident
}

// GQLWildcardLabel represents a wildcard label "%" in GQL.
//
//	%
type GQLWildcardLabel struct {
	// pos = Percent
	// end = Percent + 1

	Percent token.Pos
}

// GQLLabelBinaryExpr represents a binary operation on label expressions.
//
//	{{.Left | sql}} {{.Op}} {{.Right | sql}}
type GQLLabelBinaryExpr struct {
	// pos = Left.pos
	// end = Right.end

	Op    GQLLabelOp
	Left  GQLLabelExpression
	Right GQLLabelExpression
}

// GQLLabelUnaryExpr represents a unary operation on label expressions.
//
//	{{.Op}}{{.Expr | sql}}
type GQLLabelUnaryExpr struct {
	// pos = OpPos
	// end = Expr.end

	OpPos token.Pos
	Op    GQLLabelOp
	Expr  GQLLabelExpression
}

// GQLLabelParenExpr represents a parenthesized label expression.
//
//	({{.Expr | sql}})
type GQLLabelParenExpr struct {
	// pos = Lparen
	// end = Rparen + 1

	Lparen, Rparen token.Pos
	Expr           GQLLabelExpression
}

// GQLProperties represents property filters in GQL.
//
//	{{"{"}}{{.Fields | sqlJoin ", "}}{{"}"}}
type GQLProperties struct {
	// pos = Lbrace
	// end = Rbrace + 1

	Lbrace, Rbrace token.Pos
	Fields         []*GQLPropertyField // len(Fields) > 0
}

// GQLPropertyField represents a single property filter in GQL.
//
//	{{.Name | sql}}: {{.Value | sql}}
type GQLPropertyField struct {
	// pos = Name.pos
	// end = Value.end

	Name  *Ident
	Value Expr
}

// GQLSymbolQuantifier represents a shorthand quantifier in GQL.
//
//	{{.Op}}
type GQLSymbolQuantifier struct {
	// pos = OpPos
	// end = OpPos + 1

	OpPos token.Pos
	Op    GQLQuantifierOp
}

// GQLFixedQuantifier represents a fixed repetition in GQL.
//
//	{{"{"}}{{.Count | sql}}{{"}"}}
type GQLFixedQuantifier struct {
	// pos = Lbrace
	// end = Rbrace + 1

	Lbrace, Rbrace token.Pos
	Count          IntValue
}

// GQLBoundedQuantifier represents a range repetition in GQL.
//
//	{{"{"}}{{.Low | sqlOpt}},{{.High | sqlOpt}}{{"}"}}
type GQLBoundedQuantifier struct {
	// pos = Lbrace
	// end = Rbrace + 1

	Lbrace, Rbrace token.Pos
	Low, High      IntValue  // optional
	Comma          token.Pos // position of ","
}
