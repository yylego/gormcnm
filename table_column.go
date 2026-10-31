// Package gormcnm provides table-qualified column operations to support multi-table data retrieval
// Auto creates columns with table prefixes to facilitate JOIN operations and complex data retrieval
// Supports building complete column names with table association
//
// gormcnm 提供表限定列操作，用于多表查询
// 自动创建带表前缀的列，用于 JOIN 操作和复杂查询
// 支持构建完全限定的列名，具备表关联功能
package gormcnm

import (
	"github.com/yylego/gormcnm/internal/utils"
	"gorm.io/gorm/schema"
)

// TB creates a TableColumn through associating this column with a table, any GORM struct with a TableName method fits
// TB 通过将此列与表关联创建 TableColumn，任何带 TableName 方法的 GORM 模型都可以传
func (columnName ColumnName[TYPE]) TB(tab schema.Tabler) *TableColumn[TYPE] {
	return columnName.WithTable(tab)
}

// TC creates a TableColumn through associating this column with a table (alias of TB)
// TC 通过将此列与表关联创建 TableColumn（TB 的别名）
func (columnName ColumnName[TYPE]) TC(tab schema.Tabler) *TableColumn[TYPE] {
	return columnName.WithTable(tab)
}

// TN creates a TableColumn through associating this column with a table name string
// TN 通过将此列与表名字符串关联创建 TableColumn
func (columnName ColumnName[TYPE]) TN(tableName string) *TableColumn[TYPE] {
	return columnName.WithTableName(tableName)
}

// WithTable associates the column with a table and returns a TableColumn
// WithTable 将列与表关联并返回 TableColumn
func (columnName ColumnName[TYPE]) WithTable(tab schema.Tabler) *TableColumn[TYPE] {
	return &TableColumn[TYPE]{
		tab: tab,
		cnm: columnName,
	}
}

// WithTableName associates the column with a table name string and returns a TableColumn
// WithTableName 将列与表名字符串关联并返回 TableColumn
func (columnName ColumnName[TYPE]) WithTableName(tableName string) *TableColumn[TYPE] {
	return columnName.WithTable(plainTableName(tableName))
}

// plainTableName turns a table name string into a schema.Tabler
// plainTableName 把表名字符串当作 schema.Tabler 使用
type plainTableName string

// TableName returns the table name
// TableName 返回表名
func (name plainTableName) TableName() string {
	return string(name)
}

// TableColumn represents a combination of a table and a column.
// TableColumn 表示表和列的组合。
type TableColumn[TYPE any] struct {
	tab schema.Tabler
	cnm ColumnName[TYPE]
}

// Eq generates an equivalence condition in SQL format, ensuring type uniformity between two columns.
// Eq 生成 SQL 格式的相等条件，确保两列之间的类型一致。
func (tc *TableColumn[TYPE]) Eq(xc *TableColumn[TYPE]) string {
	return tc.Name() + " = " + xc.Name()
}

// Ne generates a SQL non-equivalence condition, ensuring type uniformity between two columns.
// Ne 生成 SQL 格式的不等条件，确保两列之间的类型一致。
func (tc *TableColumn[TYPE]) Ne(xc *TableColumn[TYPE]) string {
	return tc.Name() + " != " + xc.Name()
}

// Op generates a custom SQL operation between two columns using the specified operator.
// Op 使用指定的 operand 生成两列之间的自定义 SQL 操作。
func (tc *TableColumn[TYPE]) Op(op string, xc *TableColumn[TYPE]) string {
	return tc.Name() + " " + op + " " + xc.Name()
}

// Name returns the complete name of the column in the format "table.column".
// Name 返回列的完全限定名称，格式为 "table.column"。
func (tc *TableColumn[TYPE]) Name() string {
	return tc.tab.TableName() + "." + tc.cnm.Name()
}

// ColumnName retrieves the column name in a ColumnName format, representing the combination of the table and column.
// ColumnName 获取以 ColumnName 格式表示的列名，代表表和列的组合。
func (tc *TableColumn[TYPE]) ColumnName() ColumnName[TYPE] {
	return ColumnName[TYPE](tc.Name())
}

// Cnm retrieves the column name in a ColumnName format, representing the combination of the table and column.
// Cnm 获取以 ColumnName 格式表示的列名，代表表和列的组合。
func (tc *TableColumn[TYPE]) Cnm() ColumnName[TYPE] {
	return tc.ColumnName()
}

// Ob creates an Ordering object that sorts on the column name in the given direction.
// Ob 基于列名和方向创建一个 Ordering 对象用于指定排序。
func (tc *TableColumn[TYPE]) Ob(direction string) Ordering {
	return tc.Cnm().Ob(direction)
}

// AsAlias generates a SQL alias to the column in the format "table.column AS alias".
// AsAlias 生成列的 SQL 别名，格式为 "table.column AS alias"。
func (tc *TableColumn[TYPE]) AsAlias(alias string) string {
	return utils.ApplyAliasToColumn(tc.Name(), alias)
}

// As works the same as AsAlias, it reads like the SQL itself: table.column AS alias.
// As 与 AsAlias 相同，读起来就跟 SQL 一样：table.column AS alias。
func (tc *TableColumn[TYPE]) As(alias string) string {
	return tc.AsAlias(alias)
}

// AsName generates a SQL alias for the column using another ColumnName as the alias.
// AsName 使用另一个 ColumnName 作为别名生成列的 SQL 别名。
func (tc *TableColumn[TYPE]) AsName(alias ColumnName[TYPE]) string {
	return utils.ApplyAliasToColumn(tc.Name(), alias.Name())
}

// NameAs works the same as AsName, it reads in the SQL sequence: the name, then AS the alias.
// NameAs 与 AsName 相同，按 SQL 的顺序读：先是列名，再 AS 别名。
func (tc *TableColumn[TYPE]) NameAs(alias ColumnName[TYPE]) string {
	return tc.AsName(alias)
}
