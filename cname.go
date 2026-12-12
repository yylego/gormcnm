// Package gormcnm provides type-safe column name operations with comprehensive SQL queries support
// Auto handles comparisons, equivalence checks, range queries, pattern matching, and NULL value operations
// Supports column aliases, raw column names, and dynamic SQL generation with compile-time type-safe features
//
// gormcnm 包提供类型安全的列名操作，具有全面的 SQL 查询支持
// 自动处理比较、等值检查、范围查询、模式匹配和 NULL 值操作
// 支持列别名、原始列名和动态 SQL 生成，具有编译时类型安全特性
package gormcnm

import (
	"strings"

	"github.com/yylego/gormcnm/internal/utils"
)

/*
Defines a reusable `ColumnName` type designed to streamline and optimize SQL statement construction.
It supports a wide range of SQL operations, including comparisons, equivalence checks, range lookups,
pattern matching, and handling NULL values and boolean expressions. It also enables column aliases
and access to raw column names, providing great adaptiveness and reducing human mistakes in database code.
This package improves code readableness, reduces boilerplate, and simplifies complex statement construction, making it adaptable to dynamic SQL generation scenarios.
*/

/*
该文件定义了一个通用且可复用的 `ColumnName` 类型，旨在简化 SQL 查询字符串的构建过程。
`ColumnName` 类型表示一个列名，并提供了丰富的方法来处理各种 SQL 操作，包括比较运算、等值检查、范围查询、模式匹配、以及对 NULL 或布尔值的处理。
此外，它还支持为列生成别名，方便在复杂查询中使用，并且可以轻松获取原始列名，提供了极大的灵活性。
通过避免手动拼接查询字符串，减少了出错的风险，提升了代码的可读性与可维护性。
该工具有效减少了样板代码，且使 SQL 查询更加简洁和易于扩展，特别适用于动态生成或复杂的查询场景。
*/

// ColumnName represents a generic column name used in SQL queries
// ColumnName 表示一个通用的列名 可用于 SQL 查询
type ColumnName[TYPE any] string

// Qs creates a SQL statement with a given op.
// Returns the SQL fragment without param placeholders, used in raw SQL construction
// Most often used when building complex WHERE clauses with multiple conditions
//
// With GORM:
//
//	db.Where("name = ?", "abc").Where("type = ?", "xyz")
//
// With Qs:
//
//	const (
//		columnName = ColumnName[string]("name")  // Demo definition here
//		columnType = ColumnName[string]("type")  // Use github.com/yylego/gormcngen auto generation in projects
//	)
//	db.Where(columnName.Qs("= ?"), "abc").Where(columnType.Qs("= ?"), "xyz")
//
// Both generate: "WHERE name = ? AND type = ?"
//
// Qs 创建一个带有指定操作符的 SQL 语句。
// 返回不带参数占位符的 SQL 片段，用于原始 SQL 构建
// 最常用于构建带有多个条件的复杂 WHERE 子句
//
// 传统写法：
//
//	db.Where("name = ?", "abc").Where("type = ?", "xyz")
//
// 使用 Qs：
//
//	const (
//		columnName = ColumnName[string]("name")  // 演示用定义
//		columnType = ColumnName[string]("type")  // 项目中使用 github.com/yylego/gormcngen 自动生成
//	)
//	db.Where(columnName.Qs("= ?"), "abc").Where(columnType.Qs("= ?"), "xyz")
//
// 都生成："WHERE name = ? AND type = ?"
func (columnName ColumnName[TYPE]) Qs(op string) string {
	return string(columnName) + " " + op
}

// Op creates a SQL statement with an op and a param.
// Returns both SQL fragment and param value as a tuple used in GORM operations
// Auto handles param binding and type-safe operations when using custom ops
// Most flexible method when using custom SQL operations with param values
//
// With GORM:
//
//	db.Where("name = ?", "abc").Where("rank > ?", 100)
//
// With Op:
//
//	const (
//		columnName = ColumnName[string]("name")  // Demo definition here
//		columnRank = ColumnName[int]("rank")     // Use github.com/yylego/gormcngen auto generation in projects
//	)
//	db.Where(columnName.Op("= ?", "abc")).Where(columnRank.Op("> ?", 100))
//
// Both generate: "WHERE name = ? AND rank > ?"
//
// Op 创建一个带有操作符和参数的 SQL 语句。
// 返回 SQL 片段和参数值元组，用于 GORM 操作
// 自动处理参数绑定和自定义操作符的类型安全
// 最灵活的带参数值自定义 SQL 操作方法
//
// 传统写法：
//
//	db.Where("name = ?", "abc").Where("rank > ?", 100)
//
// 使用 Op：
//
//	const (
//		columnName = ColumnName[string]("name")  // 演示用定义
//		columnRank = ColumnName[int]("rank")     // 项目中使用 github.com/yylego/gormcngen 自动生成
//	)
//	db.Where(columnName.Op("= ?", "abc")).Where(columnRank.Op("> ?", 100))
//
// 都生成："WHERE name = ? AND rank > ?"
func (columnName ColumnName[TYPE]) Op(op string, x TYPE) (string, TYPE) {
	return string(columnName) + " " + op, x
}

// Eq creates a SQL statement to check if the column equals a given value.
// Most often used method when doing equivalence comparisons with type-safe operations and clean syntax
// Auto generates "column=?" pattern with param binding when using GORM WHERE operations
// Core building block when constructing database queries and the foundation of type-safe SQL
//
// With GORM:
//
//	db.Where("name = ?", "abc").Where("rank = ?", 100)
//
// With Eq:
//
//	const (
//		columnName = ColumnName[string]("name")  // Demo definition here
//		columnRank = ColumnName[int]("rank")     // Use github.com/yylego/gormcngen auto generation in projects
//	)
//	db.Where(columnName.Eq("abc")).Where(columnRank.Eq(100))
//
// Both generate: "WHERE name = ? AND rank = ?"
// Benefits: Type-safe operations, no typos, IDE autocompletion, refactoring support
// With *T columns, Eq(nil) yields "column=?" bound to NULL, which matches no rows in SQL; use IsNull() to match NULL.
//
// Eq 创建一个 SQL 语句来判断列是否等于给定的值。
// 最常用的相等比较方法，具有类型安全和简洁语法
// 自动生成 "column=?" 模式并为 GORM WHERE 操作绑定参数
// 所有数据库查询的基础构建块，类型安全 SQL 的基石
//
// 传统写法：
//
//	db.Where("name = ?", "abc").Where("rank = ?", 100)
//
// 使用 Eq：
//
//	const (
//		columnName = ColumnName[string]("name")  // 演示用定义
//		columnRank = ColumnName[int]("rank")     // 项目中使用 github.com/yylego/gormcngen 自动生成
//	)
//	db.Where(columnName.Eq("abc")).Where(columnRank.Eq(100))
//
// 都生成："WHERE name = ? AND rank = ?"
// 优势：类型安全、无拼写错误、IDE 自动补全、重构支持
// 指针类型的列传空指针会生成与 NULL 的等值比较，在 SQL 里匹配不到任何行；判断 NULL 请用 IsNull()。
func (columnName ColumnName[TYPE]) Eq(x TYPE) (string, TYPE) {
	return string(columnName) + "=?", x
}

// Gt creates a SQL statement to check if the column is more than a given value.
// Gt 创建一个 SQL 语句来判断列是否大于给定的值。
func (columnName ColumnName[TYPE]) Gt(x TYPE) (string, TYPE) {
	return string(columnName) + ">?", x
}

// Lt creates a SQL statement to check if the column is less than a given value.
// Lt 创建一个 SQL 语句来判断列是否小于给定的值。
func (columnName ColumnName[TYPE]) Lt(x TYPE) (string, TYPE) {
	return string(columnName) + "<?", x
}

// Gte creates a SQL statement to check if the column value at least equals the given value.
// Gte 创建一个 SQL 语句来判断列是否大于等于给定的值。
func (columnName ColumnName[TYPE]) Gte(x TYPE) (string, TYPE) {
	return string(columnName) + ">=?", x
}

// Lte creates a SQL statement to check if the column value at most equals the given value.
// Lte 创建一个 SQL 语句来判断列是否小于等于给定的值。
func (columnName ColumnName[TYPE]) Lte(x TYPE) (string, TYPE) {
	return string(columnName) + "<=?", x
}

// Ne creates a SQL statement to check if the column is not the same as a given value.
// With *T columns, Ne(nil) matches no rows in SQL; use IsNotNull() to match non-NULL values.
// Ne 创建一个 SQL 语句来判断列是否不等于给定的值。
// 指针类型的列传空指针在 SQL 里匹配不到任何行；判断非 NULL 请用 IsNotNull()。
func (columnName ColumnName[TYPE]) Ne(x TYPE) (string, TYPE) {
	return string(columnName) + "!=?", x
}

// In creates a SQL statement to check if the column's value is in a given list of values.
// In 创建一个 SQL 语句来判断列的值是否在给定的值列表中。
func (columnName ColumnName[TYPE]) In(x []TYPE) (string, []TYPE) {
	return string(columnName) + " IN(?)", x
}

// NotIn creates a SQL statement to check if the column's value is not in a given list of values.
// GORM expands a zero-length slice to NOT IN (NULL), which matches no rows. Omit the condition when there is nothing to exclude.
// NotIn 创建一个 SQL 语句来判断列的值是否不在给定的值列表中。
// GORM 将空列表展开为 NOT IN (NULL)，匹配不到记录。没有排除项时可省略该条件。
func (columnName ColumnName[TYPE]) NotIn(x []TYPE) (string, []TYPE) {
	return string(columnName) + " NOT IN(?)", x
}

// Like creates a SQL statement to check if the column's value matches a given pattern.
// Like 创建一个 SQL 语句来判断列的值是否匹配给定的模式。
func (columnName ColumnName[TYPE]) Like(x TYPE) (string, TYPE) {
	return string(columnName) + " LIKE ?", x
}

// NotLike creates a SQL statement to check if the column's value does not match a given pattern.
// NotLike 创建一个 SQL 语句来判断列的值是否不匹配给定的模式。
func (columnName ColumnName[TYPE]) NotLike(x TYPE) (string, TYPE) {
	return string(columnName) + " NOT LIKE ?", x
}

// EqFold creates a SQL statement to check if the column matches a given value ignoring case.
// It is Eq with case folded, as LikeFold is to Like and ContainsFold is to Contains.
// Both sides go through LOWER(), so the statement works the same on PostgreSQL, MySQL and SQLite.
// SQLite's built-in LOWER() folds ASCII letters and keeps non-ASCII ones unchanged.
// A plain index on the column does not serve LOWER(column); an index on LOWER(column) does.
// Values whose case carries no meaning are best stored in lowercase and queried with Eq, which a plain index serves.
// EqFold 创建一个 SQL 语句，忽略大小写判断列是否等于给定的值
// 即不分大小写的 Eq，命名规律跟 LikeFold 对应 Like、ContainsFold 对应 Contains 一样
// 两边都套 LOWER()，PostgreSQL、MySQL、SQLite 上写法相同；SQLite 自带的 LOWER() 只转换 ASCII 字母
// 列上的普通索引用不到 LOWER(列)，要走索引须建 LOWER(列) 的表达式索引
// 大小写本身没有意义的值，写入时统一成小写、查询用 Eq 更快
func (columnName ColumnName[TYPE]) EqFold(x TYPE) (string, TYPE) {
	return "LOWER(" + string(columnName) + ")=LOWER(?)", x
}

// LikeFold creates a SQL statement to check if the column's value matches a given pattern ignoring case.
// It plays the part of PostgreSQL's ILIKE, written with LOWER() so that MySQL and SQLite accept it too.
// A plain index on the column does not serve it; a pattern opening with % scans the table, as ILIKE does.
// LikeFold 创建一个 SQL 语句，忽略大小写判断列的值是否匹配给定的模式
// 作用相当于 PostgreSQL 的 ILIKE，用 LOWER() 写成，MySQL、SQLite 同样能用
// 列上的普通索引用不到它；模式以 % 开头时跟 ILIKE 一样要扫全表
func (columnName ColumnName[TYPE]) LikeFold(x TYPE) (string, TYPE) {
	return "LOWER(" + string(columnName) + ") LIKE LOWER(?)", x
}

// likeWildcardEscapes escapes the LIKE wildcards in a search text, using ! as the escape mark.
// ! works the same on PostgreSQL, MySQL and SQLite, whereas a backslash needs extra escaping on MySQL and SQLite has no default escape mark.
// likeWildcardEscapes 转义搜索文字里的 LIKE 通配符，用 ! 作转义符
// ! 在 PostgreSQL、MySQL、SQLite 上用法一致；反斜杠在 MySQL 上还要再转义一次，SQLite 又没有默认的转义符
var likeWildcardEscapes = strings.NewReplacer(
	"!",
	"!!",
	"%",
	"!%",
	"_",
	"!_",
)

// Contains creates a SQL statement to check if the column's value holds the given text.
// The % and _ in the text match themselves and are not wildcards, so a search text from an input box can go in as it is.
// Case handling comes from the database: PostgreSQL tells cases apart, while SQLite and MySQL's default collations
// treat ASCII letters of both cases alike. Use ContainsFold to ignore case on each database.
// Contains 创建一个 SQL 语句，判断列的值是否包含给定的文字
// 文字里的 % 和 _ 按字面匹配，不当通配符，所以用户输入的搜索词可以原样传进来
// 区不区分大小写由数据库决定：PostgreSQL 区分，SQLite 和 MySQL 的默认排序规则对英文字母不区分；要在各种库上都忽略大小写，用 ContainsFold
func (columnName ColumnName[TYPE]) Contains(text string) (string, string) {
	return string(columnName) + " LIKE ? ESCAPE '!'", "%" + likeWildcardEscapes.Replace(text) + "%"
}

// ContainsFold creates a SQL statement to check if the column's value holds the given text ignoring case.
// The % and _ in the text match themselves, as in Contains. The name follows the ent framework's ContainsFold predicates.
// A plain index on the column does not serve it, and the statement scans the table, as LikeFold with a leading % does.
// ContainsFold 创建一个 SQL 语句，忽略大小写判断列的值是否包含给定的文字
// 文字里的 % 和 _ 按字面匹配，跟 Contains 一样；名字沿用 ent 框架的 ContainsFold 条件
// 列上的普通索引用不到它，跟以 % 开头的 LikeFold 一样要扫全表
func (columnName ColumnName[TYPE]) ContainsFold(text string) (string, string) {
	return "LOWER(" + string(columnName) + ") LIKE LOWER(?) ESCAPE '!'", "%" + likeWildcardEscapes.Replace(text) + "%"
}

// NotEq creates a SQL statement to check if the column is not the same as a given value.
// With *T columns, NotEq(nil) matches no rows in SQL; use IsNotNull() to match non-NULL values.
// NotEq 创建一个 SQL 语句来判断列是否不等于给定的值。
// 指针类型的列传空指针在 SQL 里匹配不到任何行；判断非 NULL 请用 IsNotNull()。
func (columnName ColumnName[TYPE]) NotEq(x TYPE) (string, TYPE) {
	return columnName.Ne(x)
}

// Neq creates a SQL statement to check if the column is not the same as a given value, the name GORM Gen uses.
// With *T columns, Neq(nil) matches no rows in SQL; use IsNotNull() to match non-NULL values.
// Neq 创建一个 SQL 语句来判断列是否不等于给定的值，跟 GORM Gen 的叫法一致。
// 指针类型的列传空指针在 SQL 里匹配不到任何行；判断非 NULL 请用 IsNotNull()。
func (columnName ColumnName[TYPE]) Neq(x TYPE) (string, TYPE) {
	return columnName.Ne(x)
}

// IsNULL creates a SQL statement to check if the column is NULL.
// IsNULL 创建一个 SQL 语句来判断列是否为 NULL。
func (columnName ColumnName[TYPE]) IsNULL() string {
	return string(columnName) + " IS NULL"
}

// IsNull creates a SQL statement to check if the column is NULL.
// IsNull 创建一个 SQL 语句来判断列是否为 NULL。
func (columnName ColumnName[TYPE]) IsNull() string {
	return columnName.IsNULL()
}

// IsNotNULL creates a SQL statement to check if the column is not NULL.
// IsNotNULL 创建一个 SQL 语句来判断列是否不为 NULL。
func (columnName ColumnName[TYPE]) IsNotNULL() string {
	return string(columnName) + " IS NOT NULL"
}

// IsNotNull creates a SQL statement to check if the column is not NULL.
// IsNotNull 创建一个 SQL 语句来判断列是否不为 NULL。
func (columnName ColumnName[TYPE]) IsNotNull() string {
	return columnName.IsNotNULL()
}

// IsTRUE creates a SQL statement to check if the column's value is TRUE.
// IsTRUE 创建一个 SQL 语句来判断列的值是否为 TRUE。
func (columnName ColumnName[TYPE]) IsTRUE() string {
	return string(columnName) + " IS TRUE"
}

// IsTrue creates a SQL statement to check if the column's value is TRUE.
// IsTrue 创建一个 SQL 语句来判断列的值是否为 TRUE。
func (columnName ColumnName[TYPE]) IsTrue() string {
	return columnName.IsTRUE()
}

// IsFALSE creates a SQL statement to check if the column's value is FALSE.
// IsFALSE 创建一个 SQL 语句来判断列的值是否为 FALSE。
func (columnName ColumnName[TYPE]) IsFALSE() string {
	return string(columnName) + " IS FALSE"
}

// IsFalse creates a SQL statement to check if the column's value is FALSE.
// IsFalse 创建一个 SQL 语句来判断列的值是否为 FALSE。
func (columnName ColumnName[TYPE]) IsFalse() string {
	return columnName.IsFALSE()
}

// BetweenAND creates a SQL statement to check if the column's value is between two given values.
// BetweenAND 创建一个 SQL 语句来判断列的值是否介于两个给定的值之间。
func (columnName ColumnName[TYPE]) BetweenAND(arg1, arg2 TYPE) (string, TYPE, TYPE) {
	return string(columnName) + " BETWEEN ? AND ?", arg1, arg2
}

// BetweenAnd creates a SQL statement to check if the column's value is between two given values.
// BetweenAnd 创建一个 SQL 语句来判断列的值是否介于两个给定的值之间。
func (columnName ColumnName[TYPE]) BetweenAnd(arg1, arg2 TYPE) (string, TYPE, TYPE) {
	return columnName.BetweenAND(arg1, arg2)
}

// Between creates a SQL statement to check if the column's value is between two given values.
// Auto provides most intuitive function name when doing range queries, enhancing the development experience
// Developers often search the "Between" keyword when looking up BETWEEN SQL operations
//
// Between 创建一个 SQL 语句来判断列的值是否介于两个给定的值之间。
// 自动提供范围查询最直观的函数名，提升开发体验
// 开发者查找 BETWEEN SQL 操作时通常搜索 "Between"
func (columnName ColumnName[TYPE]) Between(arg1, arg2 TYPE) (string, TYPE, TYPE) {
	return columnName.BetweenAND(arg1, arg2)
}

// NotBetween creates a SQL statement to check if the column's value is NOT between two given values.
// Auto provides the counterpart to Between operation, completing range queries functions
// Most often used to exclude specific value ranges from the results
//
// NotBetween 创建一个 SQL 语句来判断列的值是否不在两个给定的值之间。
// 自动提供与 Between 操作对应的反向操作，完善范围查询功能
// 最常用于从查询结果中排除特定的值范围
func (columnName ColumnName[TYPE]) NotBetween(arg1, arg2 TYPE) (string, TYPE, TYPE) {
	return string(columnName) + " NOT BETWEEN ? AND ?", arg1, arg2
}

// OnEq creates a SQL statement to check if the column matches a second column in an ON clause.
// OnEq 创建一个 SQL 语句来判断列是否在 ON 子句中等于另一列。
func (columnName ColumnName[TYPE]) OnEq(name ColumnName[TYPE]) string {
	return string(columnName) + "=" + string(name)
}

// OnNe creates a SQL statement to check if the column differs from a second column in an ON clause.
// OnNe 创建一个 SQL 语句来判断列是否在 ON 子句中不等于另一列。
func (columnName ColumnName[TYPE]) OnNe(name ColumnName[TYPE]) string {
	return string(columnName) + "!=" + string(name)
}

// Name returns the raw column name.
// Name 返回原始的列名。
func (columnName ColumnName[TYPE]) Name() string {
	return string(columnName)
}

// RawName returns the raw column name.
// RawName 返回原始的列名。
func (columnName ColumnName[TYPE]) RawName() string {
	return columnName.Name()
}

// AsAlias returns the column name with applied alias.
// AsAlias 返回带有别名的列名。
func (columnName ColumnName[TYPE]) AsAlias(alias string) string {
	return utils.AppendAliasToColumn(columnName.Name(), alias)
}

// As works the same as AsAlias, it reads like the SQL itself: name AS alias.
// As 与 AsAlias 相同，读起来就跟 SQL 一样：name AS alias。
func (columnName ColumnName[TYPE]) As(alias string) string {
	return columnName.AsAlias(alias)
}

// AsName generates a SQL alias when using the specified ColumnName as the alias.
// AsName 使用指定的 ColumnName 作为别名生成列的 SQL 别名。
func (columnName ColumnName[TYPE]) AsName(alias ColumnName[TYPE]) string {
	return utils.AppendAliasToColumn(columnName.Name(), string(alias))
}

// NameAs works the same as AsName, it reads in the SQL sequence: the name, then AS the alias.
// NameAs 与 AsName 相同，按 SQL 的顺序读：先是列名，再 AS 别名。
func (columnName ColumnName[TYPE]) NameAs(alias ColumnName[TYPE]) string {
	return columnName.AsName(alias)
}
