// Package gormcnm provides advanced column operations including math expressions and aggregate functions
// Creates GORM expressions with ExprAdd, ExprSub, ExprMul, ExprDiv and aggregate operations
// Supports building complex SQL operations with type-safe column expressions and GORM integration
//
// gormcnm 包提供高级列操作，包括数学表达式和聚合函数
// 创建 GORM 表达式，包含 ExprAdd、ExprSub、ExprMul、ExprDiv 和聚合操作
// 支持使用类型安全的列表达式构建复杂 SQL 操作，具有 GORM 集成

package gormcnm

import (
	"github.com/yylego/gormcnm/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SafeCnm surrounds a single column name with the supplied quote bytes. It leaves the contents intact.
// SafeCnm 使用给定的引号字节包围列名，不转义列名内容。
// Quote the table name and the column name one at a time, using the quotes the SQL dialect accepts.
// 表名和列名分别加引号，引号按相应 SQL 方言选用。
// Usage example: db.Select("`type`").Find(&one) demonstrates the standard pattern.
// 使用示例：db.Select("`type`").Find(&one) 展示了标准使用模式。
func (columnName ColumnName[TYPE]) SafeCnm(quote string) ColumnName[TYPE] {
	switch len(quote) {
	case 0: // If no quote is provided, we just add spaces around the column name.
		// 如果没有提供引号，我们将列名周围加上空格作为默认处理。
		return ColumnName[TYPE](" " + string(columnName) + " ")
	case 1: // When the quote has one byte like "`", `"`
		// 如果引号是一个单字符（例如 "`" 或 `"`）
		return ColumnName[TYPE](quote + string(columnName) + quote)
	case 2: // If the quote is two characters like `""`, "``", "[]"
		// 如果引号是两个字符（例如 `""`、 "``"、 "[]")
		return ColumnName[TYPE](quote[:1] + string(columnName) + quote[1:])
	default: // Not recommended but not panic, use default quote
		// 不推荐这样做，但也不抛异常，给个默认的结果
		return ColumnName[TYPE](`"` + string(columnName) + `"`)
	}
}

// ExprAdd creates a GORM expression to add a value to the column.
// ExprAdd: 创建一个 GORM 表达式，将一个值加到列中。
func (columnName ColumnName[TYPE]) ExprAdd(v TYPE) clause.Expr {
	return gorm.Expr(string(columnName)+" + ?", v)
}

// ExprSub creates a GORM expression to subtract a value from the column.
// ExprSub: 创建一个 GORM 表达式，从列中减去一个值。
func (columnName ColumnName[TYPE]) ExprSub(v TYPE) clause.Expr {
	return gorm.Expr(string(columnName)+" - ?", v)
}

// ExprMul creates a GORM expression when doing multiplication with the column and a value.
// ExprMul: 创建一个 GORM 表达式，将列乘以一个值。
func (columnName ColumnName[TYPE]) ExprMul(v TYPE) clause.Expr {
	return gorm.Expr(string(columnName)+" * ?", v)
}

// ExprDiv creates a GORM expression that computes column / v.
// ExprDiv: 创建一个 GORM 表达式，将列除以一个值。
func (columnName ColumnName[TYPE]) ExprDiv(v TYPE) clause.Expr {
	return gorm.Expr(string(columnName)+" / ?", v)
}

// ExprConcat creates a GORM expression to concatenate a string to the column.
// ExprConcat: 创建一个 GORM 表达式，将字符串连接到列。
func (columnName ColumnName[TYPE]) ExprConcat(v TYPE) clause.Expr {
	return gorm.Expr("CONCAT("+string(columnName)+", ?)", v)
}

// ExprReplace creates a GORM expression to replace text in the column.
// ExprReplace: 创建一个 GORM 表达式，替换列中的文本。
func (columnName ColumnName[TYPE]) ExprReplace(oldValue, newValue TYPE) clause.Expr {
	return gorm.Expr("REPLACE("+string(columnName)+", ?, ?)", oldValue, newValue)
}

// Ob creates an ordering clause using this column and the supplied direction, such as ASC/DESC.
// Ob: 创建一个带有指定方向（ASC 或 DESC）的 ORDER BY 子句。
func (columnName ColumnName[TYPE]) Ob(direction string) Ordering {
	return Ordering(string(columnName) + " " + direction)
}

// Asc creates an ascending ORDER BY column as a GORM clause, used as db.Order(cls.Name.Asc()).
// The column name is passed as-is (Raw), matching Ob, so expressions and table-qualified names remain intact.
// Asc: 创建 GORM 识别的升序排序子句，用法 db.Order(cls.Name.Asc())。
// 传入的列名保持原样（Raw），与 Ob 一致，表达式和带表名的列名都不会被改写。
func (columnName ColumnName[TYPE]) Asc() clause.OrderByColumn {
	return clause.OrderByColumn{
		Column: clause.Column{
			Name: string(columnName),
			Raw:  true,
		},
	}
}

// Desc creates a descending ORDER BY column as a GORM clause, used as db.Order(cls.Name.Desc()).
// The column name is passed as-is (Raw), matching Ob, so expressions and table-qualified names remain intact.
// Desc: 创建 GORM 识别的降序排序子句，用法 db.Order(cls.Name.Desc())。
// 传入的列名保持原样（Raw），与 Ob 一致，表达式和带表名的列名都不会被改写。
func (columnName ColumnName[TYPE]) Desc() clause.OrderByColumn {
	return clause.OrderByColumn{
		Column: clause.Column{
			Name: string(columnName),
			Raw:  true,
		},
		Desc: true,
	}
}

// Qc creates a condition when using the provided op (e.g., '=', '>', etc.) with this column.
// Qc: 使用提供的运算符（例如 '=', '>', 等）为列创建条件。
func (columnName ColumnName[TYPE]) Qc(op string) QsConjunction {
	return QsConjunction(string(columnName) + " " + op)
}

// ColumnCondition creates a condition when using the provided op (e.g., '=', '>', etc.) with this column.
// ColumnCondition: 使用提供的运算符（例如 '=', '>', 等）为列创建条件。
func (columnName ColumnName[TYPE]) ColumnCondition(op string) QsConjunction {
	return columnName.Qc(op)
}

// Qx creates a condition with an op and a value when using this column, designed to build complex queries.
// Qx: 创建带有运算符和值的条件，用于构建复杂的查询。
func (columnName ColumnName[TYPE]) Qx(op string, x TYPE) *QxConjunction {
	return NewQxConjunction(columnName.Qc(op).Qs(), x)
}

// ColumnConditionWithValue creates a condition with an op and a value when using this column, designed to build complex queries.
// ColumnConditionWithValue: 创建带有运算符和值的列条件，用于构建复杂的查询。
func (columnName ColumnName[TYPE]) ColumnConditionWithValue(op string, x TYPE) *QxConjunction {
	return columnName.Qx(op, x)
}

// Kw creates a map with a single column-value mapping.
// Kw: 创建一个包含单个键值对的 map。
func (columnName ColumnName[TYPE]) Kw(x TYPE) ColumnValueMap {
	return ColumnValueMap{string(columnName): x}
}

// CreateColumnValueMap creates a map with a single column-value mapping.
// CreateColumnValueMap: 创建一个包含单个键值对的 map。
func (columnName ColumnName[TYPE]) CreateColumnValueMap(x TYPE) ColumnValueMap {
	return columnName.Kw(x)
}

// Kv returns a column-value mapping, works with GORM's Update function.
// Kv: 返回键值对，适用于 GORM 的 Update 函数。
func (columnName ColumnName[TYPE]) Kv(x TYPE) (string, TYPE) {
	return string(columnName), x
}

// ColumnKeyAndValue returns a column-value mapping, works with GORM's Update function.
// ColumnKeyAndValue: 返回键值对，适用于 GORM 的 Update 函数。
func (columnName ColumnName[TYPE]) ColumnKeyAndValue(x TYPE) (string, TYPE) {
	return columnName.Kv(x)
}

// KeExp extends Kv to return a column-expression mapping accepted in GORM's Update function.
// KeExp: 扩展 Kv，返回键表达式对，适用于 GORM 的 Update 函数，支持表达式。
func (columnName ColumnName[TYPE]) KeExp(x clause.Expr) (string, clause.Expr) {
	return string(columnName), x
}

// KeAdd is used in updates where a value is added to the field (e.g., incrementing a value).
// Returns (columnName, gorm.Expr) tuple to use in UpdateColumn operations.
//
// With Gorm:
//
//	db.UpdateColumn("score", gorm.Expr("score + ?", 10))
//
// With KeAdd:
//
//	db.UpdateColumn(cls.Score.KeAdd(10))
//
// Both generate: "UPDATE ... SET score = score + 10"
//
// KeAdd: 用于更新字段时，将一个值加到字段上（例如递增一个值）。
// 返回 (列名, gorm.Expr) 元组，用于 UpdateColumn 操作。
//
// 传统写法：
//
//	db.UpdateColumn("score", gorm.Expr("score + ?", 10))
//
// 使用 KeAdd：
//
//	db.UpdateColumn(cls.Score.KeAdd(10))
//
// 都生成："UPDATE ... SET score = score + 10"
func (columnName ColumnName[TYPE]) KeAdd(x TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprAdd(x))
}

// KeSub is used in updates where a value is subtracted from the field (e.g., decrementing a value).
// Returns (columnName, gorm.Expr) tuple to use in UpdateColumn operations.
//
// With Gorm:
//
//	db.UpdateColumn("seats", gorm.Expr("seats - ?", 1))
//
// With KeSub:
//
//	db.UpdateColumn(cls.Seats.KeSub(1))
//
// Both generate: "UPDATE ... SET seats = seats - 1"
//
// KeSub: 用于更新字段时，将一个值从字段中减去（例如递减一个值）。
// 返回 (列名, gorm.Expr) 元组，用于 UpdateColumn 操作。
//
// 传统写法：
//
//	db.UpdateColumn("seats", gorm.Expr("seats - ?", 1))
//
// 使用 KeSub：
//
//	db.UpdateColumn(cls.Seats.KeSub(1))
//
// 都生成："UPDATE ... SET seats = seats - 1"
func (columnName ColumnName[TYPE]) KeSub(x TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprSub(x))
}

// ExprAddExcluded adds the value proposed in an insert onto the value the row holds, in an ON CONFLICT DO UPDATE clause.
// ExprAddExcluded: 在 ON CONFLICT DO UPDATE 中，把本次插入带来的值加到表里已有的值上。
//
// Both sides come with a table name, as a bare column name is ambiguous in that clause.
// The excluded table belongs to PostgreSQL and SQLite, so this does not suit MySQL.
//
// 两边都带表名：这个子句里只写列名会有歧义。
// excluded 是 PostgreSQL 和 SQLite 的写法，MySQL 不适用。
func (columnName ColumnName[TYPE]) ExprAddExcluded() clause.Expr {
	return gorm.Expr(
		"? + ?",
		clause.Column{
			Table: clause.CurrentTable,
			Name:  columnName.Name(),
		},
		clause.Column{
			Table: "excluded",
			Name:  columnName.Name(),
		},
	)
}

// NameAddExcluded pairs the column name with ExprAddExcluded, such as a counting upsert: insert the row, else add onto it.
// NameAddExcluded: 列名配上 ExprAddExcluded，用于计数类的 upsert：没有这一行就新增，有就累加。
//
//	db.Clauses(clause.OnConflict{
//		Columns:   []clause.Column{{Name: cls.ID.Name()}},
//		DoUpdates: clause.Assignments(cls.Kw(cls.Wins.NameAddExcluded()).AsMap()),
//	}).Create(&row)
func (columnName ColumnName[TYPE]) NameAddExcluded() (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprAddExcluded())
}

// KeMul produces an update expression that multiplies the field and x, such as a scale adjustment.
// KeMul: 用于更新字段时，将字段乘以一个值（例如缩放一个值）。
func (columnName ColumnName[TYPE]) KeMul(x TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprMul(x))
}

// KeDiv produces an update expression that computes field / x.
// KeDiv: 用于更新字段时，将字段除以一个值（例如分割一个值）。
func (columnName ColumnName[TYPE]) KeDiv(x TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprDiv(x))
}

// KeConcat is used in updates where a string is concatenated to the field (e.g., appending text).
// KeConcat: 用于更新字段时，将字符串连接到字段（例如追加文本）。
func (columnName ColumnName[TYPE]) KeConcat(x TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprConcat(x))
}

// KeReplace is used in updates where text in the field is replaced (e.g., updating patterns).
// KeReplace: 用于更新字段时，替换字段中的文本（例如更新模式）。
func (columnName ColumnName[TYPE]) KeReplace(oldValue, newValue TYPE) (string, clause.Expr) {
	return columnName.KeExp(columnName.ExprReplace(oldValue, newValue))
}

// Count creates a COUNT queries statement on the column, excluding NULL values.
// Count: 创建一个 COUNT 查询，只统计非 NULL 值的列。
func (columnName ColumnName[TYPE]) Count() string {
	return "COUNT(" + string(columnName) + ")"
}

// CountAs creates a COUNT statement with an AS alias, used when scanning into a struct field.
// CountAs: 创建带 AS 别名的 COUNT 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) CountAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.Count(), alias)
}

// CountDistinct creates a COUNT DISTINCT queries statement on the given column, skipping NULL values in the count.
// CountDistinct: 创建一个 COUNT DISTINCT 查询，用于给定列，跳过 NULL 值。
func (columnName ColumnName[TYPE]) CountDistinct() string {
	return "COUNT(DISTINCT(" + string(columnName) + "))"
}

// CountDistinctAs creates a COUNT DISTINCT statement with an AS alias, used when scanning into a struct field.
// CountDistinctAs: 创建带 AS 别名的 COUNT DISTINCT 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) CountDistinctAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.CountDistinct(), alias)
}

// Sum creates a SUM aggregate statement on the column.
// Sum: 创建一个 SUM 聚合查询，计算列值的总和。
func (columnName ColumnName[TYPE]) Sum() string {
	return "SUM(" + string(columnName) + ")"
}

// SumAs creates a SUM statement with an AS alias, used when scanning into a struct field.
// SumAs: 创建带 AS 别名的 SUM 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) SumAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.Sum(), alias)
}

// Avg creates an AVG aggregate statement on the column.
// Avg: 创建一个 AVG 聚合查询，计算列值的平均值。
func (columnName ColumnName[TYPE]) Avg() string {
	return "AVG(" + string(columnName) + ")"
}

// AvgAs creates an AVG statement with an AS alias, used when scanning into a struct field.
// AvgAs: 创建带 AS 别名的 AVG 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) AvgAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.Avg(), alias)
}

// Max creates a MAX aggregate statement on the column.
// Max: 创建一个 MAX 聚合查询，获取列的最大值。
func (columnName ColumnName[TYPE]) Max() string {
	return "MAX(" + string(columnName) + ")"
}

// MaxAs creates a MAX statement with an AS alias, used when scanning into a struct field.
// MaxAs: 创建带 AS 别名的 MAX 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) MaxAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.Max(), alias)
}

// Min creates a MIN aggregate statement on the column.
// Min: 创建一个 MIN 聚合查询，获取列的最小值。
func (columnName ColumnName[TYPE]) Min() string {
	return "MIN(" + string(columnName) + ")"
}

// MinAs creates a MIN statement with an AS alias, used when scanning into a struct field.
// MinAs: 创建带 AS 别名的 MIN 查询，扫描到结构体字段时使用。
func (columnName ColumnName[TYPE]) MinAs(alias string) string {
	return utils.AppendAliasToColumn(columnName.Min(), alias)
}
