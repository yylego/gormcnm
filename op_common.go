// Package gormcnm provides common column operation patterns and utilities functions
// Auto exposes ColumnOperationClass with queries conditions, select statements, and JOIN operations
// Supports building reusable operation patterns with scope management and variable tracking
//
// gormcnm 包提供常用列操作模式和实用函数
// 自动暴露 ColumnOperationClass，包含查询条件、select 语句和 JOIN 操作
// 支持构建可重用的操作模式，具有作用域管理和变量追踪
package gormcnm

import (
	"maps"
	"slices"
	"strings"

	"github.com/yylego/gormcnm/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ColumnOperationClass provides a set of common methods to handle column operations in database queries.
// ColumnOperationClass 提供一组常用的数据库列操作工具函数。
type ColumnOperationClass struct{}

// OK always returns true and provides a simple condition.
// Its main purpose is to provide a compact scope in which variables exist just within
// the condition block. Scope limitation keeps code clean and makes the logic simple to understand.
//
// OK 始终返回 true，提供一个简单的条件。
// 主要目的是提供一个紧凑的作用域，变量仅在条件块内有效。
// 作用域限制使代码整洁，逻辑易于理解。
func (op *ColumnOperationClass) OK() bool {
	return true
}

// CreateCondition creates a new QxConjunction with the provided statement and arguments.
// CreateCondition 根据提供的语句和参数创建一个新的 QxConjunction。
func (op *ColumnOperationClass) CreateCondition(stmt string, args ...any) *QxConjunction {
	return NewQxConjunction(stmt, args...)
}

// NewQx creates a new QxConjunction with the provided statement and arguments.
// NewQx 根据提供的语句和参数创建一个新的 QxConjunction。
func (op *ColumnOperationClass) NewQx(stmt string, args ...any) *QxConjunction {
	return NewQxConjunction(stmt, args...)
}

// Qx returns a new QxConjunction with the provided statement and arguments.
// Qx 返回一个新的 QxConjunction，使用提供的语句和参数。
func (op *ColumnOperationClass) Qx(stmt string, args ...any) *QxConjunction {
	return NewQxConjunction(stmt, args...)
}

// CreateSelect creates a new SelectStatement with the provided statement and arguments.
// CreateSelect 根据提供的语句和参数创建一个新的 SelectStatement。
func (op *ColumnOperationClass) CreateSelect(stmt string, args ...any) *SelectStatement {
	return NewSelectStatement(stmt, args...)
}

// NewSx creates a new SelectStatement with the provided statement and arguments.
// NewSx 根据提供的语句和参数创建一个新的 SelectStatement。
func (op *ColumnOperationClass) NewSx(stmt string, args ...any) *SelectStatement {
	return NewSelectStatement(stmt, args...)
}

// Sx returns a new SelectStatement with the provided statement and arguments.
// Sx 返回一个新的 SelectStatement，使用提供的语句和参数。
func (op *ColumnOperationClass) Sx(stmt string, args ...any) *SelectStatement {
	return NewSelectStatement(stmt, args...)
}

// NewColumnValueMap creates a new ColumnValueMap using the NewKw function.
// NewColumnValueMap 使用 NewKw 函数创建一个新的 ColumnValueMap。
func (op *ColumnOperationClass) NewColumnValueMap() ColumnValueMap {
	return NewKw()
}

// NewKw creates a new ColumnValueMap using the Kw function.
// NewKw 使用 Kw 函数创建一个新的 ColumnValueMap。
func (op *ColumnOperationClass) NewKw() ColumnValueMap {
	return NewKw()
}

// CreateColumnValueMap creates a ColumnValueMap using the provided column name and value.
// CreateColumnValueMap 根据提供的列名和值创建一个 ColumnValueMap。
func (op *ColumnOperationClass) CreateColumnValueMap(columnName string, value any) ColumnValueMap {
	return Kw(columnName, value)
}

// Kw creates a ColumnValueMap using the provided column name and value.
// Kw 根据提供的列名和值创建一个 ColumnValueMap。
func (op *ColumnOperationClass) Kw(columnName string, value any) ColumnValueMap {
	return Kw(columnName, value)
}

// Where applies the provided QxConjunctions to the given gorm.DB statement.
// Where 将提供的 QxConjunction 应用到给定的 gorm.DB 语句。
func (op *ColumnOperationClass) Where(db *gorm.DB, qxs ...*QxConjunction) *gorm.DB {
	for _, qx := range qxs {
		db = db.Where(qx.Qs(), qx.args...)
	}
	return db
}

// OrderByColumns applies the provided Ordering objects to the given gorm.DB statement.
// OrderByColumns 将提供的 Ordering 对象应用到给定的 gorm.DB 语句。
func (op *ColumnOperationClass) OrderByColumns(db *gorm.DB, obs ...Ordering) *gorm.DB {
	for _, ob := range obs {
		db = db.Order(ob.Ox())
	}
	return db
}

// UpdateColumns updates the columns of the given gorm.DB statement with the provided ColumnValueMaps.
// UpdateColumns 使用提供的 ColumnValueMap 更新给定的 gorm.DB 语句的列。
func (op *ColumnOperationClass) UpdateColumns(db *gorm.DB, kws ...ColumnValueMap) *gorm.DB {
	mp := map[string]any{}
	for _, kw := range kws {
		maps.Copy(mp, kw.AsMap())
	}
	return db.UpdateColumns(mp)
}

// ColumnNameInterface is anything that gives a column name, such as ColumnName and TableColumn
// ColumnNameInterface 表示能给出列名的东西，比如 ColumnName 和 TableColumn
type ColumnNameInterface interface {
	Name() string
}

// CombineColumnNames combines the names of the provided columns into a single string.
// CombineColumnNames 将提供的列的名称组合成一个字符串。
func (op *ColumnOperationClass) CombineColumnNames(a ...ColumnNameInterface) string {
	return strings.Join(op.ColumnNames(a...), ", ")
}

// MergeNames combines the names of the provided columns into a single string.
// MergeNames 将提供的列的名称组合成一个字符串。
func (op *ColumnOperationClass) MergeNames(a ...ColumnNameInterface) string {
	return op.CombineColumnNames(a...)
}

// ColumnNames returns the names of the given columns, e.g. the columns an upsert updates:
// clause.AssignmentColumns(cls.ColumnNames(cls.Name, cls.Age))
// ColumnNames 返回这些列的名称，例如 upsert 要更新的列：clause.AssignmentColumns(cls.ColumnNames(cls.Name, cls.Age))
func (op *ColumnOperationClass) ColumnNames(columns ...ColumnNameInterface) []string {
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.Name())
	}
	return names
}

// ClauseColumns turns the given columns into GORM clause columns, e.g. the conflict target of an upsert:
// clause.OnConflict{Columns: cls.ClauseColumns(cls.Code, cls.Date)}
// Pass plain columns, without a table prefix, since each name goes in as it is
// ClauseColumns 把这些列转成 GORM 的子句列，例如 upsert 的冲突列：clause.OnConflict{Columns: cls.ClauseColumns(cls.Code, cls.Date)}
// 传不带表名前缀的普通列，名称会原样放进去
func (op *ColumnOperationClass) ClauseColumns(columns ...ColumnNameInterface) []clause.Column {
	clauseColumns := make([]clause.Column, 0, len(columns))
	for _, column := range columns {
		clauseColumns = append(clauseColumns, clause.Column{
			Name: column.Name(),
		})
	}
	return clauseColumns
}

// CombineNameGroups joins the given groups of names into one comma-separated string, e.g. ["a", "b"], ["c"] → "a, b, c"
// CombineNameGroups 将几组名字拼成一个逗号分隔的字符串，如 ["a", "b"]、["c"] → "a, b, c"
func (op *ColumnOperationClass) CombineNameGroups(groups ...[]string) string {
	return strings.Join(slices.Concat(groups...), ", ")
}

// MergeNameGroups works the same as CombineNameGroups, the short name.
// MergeNameGroups 与 CombineNameGroups 相同，是简短的名字。
func (op *ColumnOperationClass) MergeNameGroups(groups ...[]string) string {
	return op.CombineNameGroups(groups...)
}

// CombineExpressions joins the provided SQL expressions with commas, e.g. "name AS who, COUNT(*) AS cnt".
// CombineExpressions 将提供的 SQL 表达式用逗号拼接，如 "name AS who, COUNT(*) AS cnt"。
func (op *ColumnOperationClass) CombineExpressions(a ...string) string {
	return strings.Join(a, ", ")
}

// Merge works the same as CombineExpressions, the short name.
// Merge 与 CombineExpressions 相同，是简短的名字。
func (op *ColumnOperationClass) Merge(a ...string) string {
	return op.CombineExpressions(a...)
}

// Count returns a SQL statement that counts the records.
// Count 返回一个计算记录数量的 SQL 语句。
func (op *ColumnOperationClass) Count() string {
	return "COUNT(*)"
}

// CountAs returns the Count statement with an AS alias, used when scanning into a struct field.
// CountAs 返回带 AS 别名的 Count 语句，扫描到结构体字段时使用。
func (op *ColumnOperationClass) CountAs(alias string) string {
	return utils.AppendAliasToColumn(op.Count(), alias)
}

// CountCaseWhen returns a SQL statement that counts the records with a CASE WHEN condition.
// CountCaseWhen 返回一个计算记录数量的 SQL 语句，带有 CASE WHEN 条件。
func (op *ColumnOperationClass) CountCaseWhen(condition string) string {
	return "COUNT(CASE WHEN (" + condition + ") THEN 1 END)"
}

// CountCaseWhenAs returns the CountCaseWhen statement with an AS alias, used when scanning into a struct field.
// CountCaseWhenAs 返回带 AS 别名的 CountCaseWhen 语句，扫描到结构体字段时使用。
func (op *ColumnOperationClass) CountCaseWhenAs(condition string, alias string) string {
	return utils.AppendAliasToColumn(op.CountCaseWhen(condition), alias)
}

// CountCaseWhenQxSx returns a SelectStatement with a COUNT CASE WHEN condition applied, using the provided QxConjunction and alias.
// CountCaseWhenQxSx 返回一个带有 COUNT CASE WHEN 条件的 SelectStatement，使用提供的 QxConjunction 和别名。
func (op *ColumnOperationClass) CountCaseWhenQxSx(qx *QxConjunction, alias string) *SelectStatement {
	return NewSelectStatement(
		op.CountCaseWhenAs(qx.Qs(), alias),
		qx.Args()...,
	)
}

// CombineSelectStatements combines multiple SelectStatements into a single SelectStatement.
// CombineSelectStatements 将多个 SelectStatement 组合成一个 SelectStatement。
func (op *ColumnOperationClass) CombineSelectStatements(cs ...*SelectStatement) *SelectStatement {
	return combineSelectStatements(cs)
}

// MergeSelects works the same as CombineSelectStatements, the short name.
// MergeSelects 与 CombineSelectStatements 相同，是简短的名字。
func (op *ColumnOperationClass) MergeSelects(cs ...*SelectStatement) *SelectStatement {
	return op.CombineSelectStatements(cs...)
}

// Select applies the provided SelectStatements to the given gorm.DB statement.
// The statements are combined into one db.Select, since each db.Select replaces the columns selected before.
// Select 将提供的 SelectStatement 应用到给定的 gorm.DB 语句。
// 它们会合并成一次 db.Select 调用，因为每次调用 db.Select 都会覆盖之前选中的列。
func (op *ColumnOperationClass) Select(db *gorm.DB, sxs ...*SelectStatement) *gorm.DB {
	if len(sxs) == 0 {
		return db
	}
	sx := op.CombineSelectStatements(sxs...)
	return db.Select(sx.Qs(), sx.Args()...)
}
