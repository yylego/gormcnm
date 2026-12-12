// Package gormcnmjson enables type-safe JSON column operations within GORM
// Supports SQLite JSON functions with compile-time type checking; escapes apostrophes in JSON paths
// Works with both string and []byte JSON column types
//
// gormcnmjson 为 GORM 提供类型安全的 JSON 列操作
// 支持 SQLite JSON 函数并提供编译时类型检查，JSON 路径中的单引号会转义
// 同时支持 string 和 []byte 类型的 JSON 列
package gormcnmjson

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Column represents a JSON column with type-safe SQL operations
// Provides methods to generate JSON-specific SQL expressions
//
// Column 表示一个 JSON 列，提供类型安全的 SQL 操作
// 提供生成 JSON 特定 SQL 表达式的方法
type Column struct {
	name string // Column name in database // 数据库中的列名
}

// New creates a Column from a ColumnName with generic type support
// Accepts both string and []byte column types with versatile options
//
// New 从 ColumnName 创建 Column，支持泛型类型
// 接受 string 和 []byte 列类型，提供多种选择
func New[T ~string | ~[]byte](columnName gormcnm.ColumnName[T]) Column {
	return Column{
		name: columnName.Name(),
	}
}

// Raw creates a Column from a []byte-based ColumnName
// Dedicated creation function to handle datatypes.JSON and related []byte types
//
// Raw 从基于 []byte 的 ColumnName 创建 Column
// 专门用于 datatypes.JSON 和相关的 []byte 类型
func Raw[T ~[]byte](columnName gormcnm.ColumnName[T]) Column {
	return Column{
		name: columnName.Name(),
	}
}

// Name returns the underlying column name as a string
// Use this when you need the raw column name in SQL expressions
//
// Name 返回底层列名字符串
// 当需要在 SQL 表达式中使用原始列名时使用此方法
func (co Column) Name() string {
	return co.name
}

// jsonValue lists the Go types that a JSON leaf value maps to; Get and Set reject types outside this set at compile time
// jsonValue 列出 JSON 标量能对应的 Go 类型；Get 和 Set 传入其他类型会编译失败
type jsonValue interface {
	~string | ~int | ~int64 | ~float64 | ~bool
}

func jsonPath(path string) string {
	if strings.HasPrefix(path, "[") {
		return "$" + path
	}
	return "$." + path
}

func quotePath(path string) string {
	return "'" + strings.ReplaceAll(jsonPath(path), "'", "''") + "'"
}

// Get extracts a JSON value using the ->> operation as a typed ColumnName, e.g. Get[string]("brand"), Get[int]("price")
// Integers and booleans get CAST AS INTEGER, floats get CAST AS REAL, including named types with these underlying kinds
//
// Get 使用 ->> 操作提取 JSON 值，返回带类型的 ColumnName，如 Get[string]("brand")、Get[int]("price")
// 整数和布尔转为 INTEGER、浮点转为 REAL，同样支持以这些类型定义的命名类型
func (co Column) Get[T jsonValue](path string) gormcnm.ColumnName[T] {
	stmt := fmt.Sprintf("%s ->> %s", co.name, quotePath(path))
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Int, reflect.Int64, reflect.Bool:
		stmt = "CAST(" + stmt + " AS INTEGER)"
	case reflect.Float64:
		stmt = "CAST(" + stmt + " AS REAL)"
	}
	return gormcnm.ColumnName[T](stmt)
}

// Extract extracts a JSON sub-object using the -> operation
// Returns a Column that supports nested operations
//
// Extract 使用 -> 操作提取 JSON 子对象
// 返回 Column 用于额外的嵌套操作
func (co Column) Extract(path string) Column {
	return Column{
		name: fmt.Sprintf("%s -> %s", co.name, quotePath(path)),
	}
}

// Length returns the length of a JSON text/object using JSON_ARRAY_LENGTH
// If path is blank, measures the root JSON; otherwise measures the nested path
//
// Length 使用 JSON_ARRAY_LENGTH 返回 JSON 数组的长度
// 如果 path 为空则测量根 JSON，否则测量嵌套路径
func (co Column) Length(path string) gormcnm.ColumnName[int] {
	if path == "" {
		return gormcnm.ColumnName[int](
			fmt.Sprintf("JSON_ARRAY_LENGTH(%s)", co.name),
		)
	}
	return gormcnm.ColumnName[int](
		fmt.Sprintf("JSON_ARRAY_LENGTH(%s, %s)", co.name, quotePath(path)),
	)
}

// Type returns the JSON type of a value using JSON_TYPE function
// If path is blank, checks root JSON type; otherwise checks the nested path
//
// Type 使用 JSON_TYPE 函数返回 JSON 值的类型
// 如果 path 为空则检查根 JSON 类型，否则检查嵌套路径
func (co Column) Type(path string) gormcnm.ColumnName[string] {
	if path == "" {
		return gormcnm.ColumnName[string](
			fmt.Sprintf("JSON_TYPE(%s)", co.name),
		)
	}
	return gormcnm.ColumnName[string](
		fmt.Sprintf("JSON_TYPE(%s, %s)", co.name, quotePath(path)),
	)
}

// Valid checks if the JSON text has a valid format using JSON_VALID
// Returns 1 if JSON is valid, 0 if JSON is invalid
//
// Valid 使用 JSON_VALID 检查 JSON 文本是否格式正确
// 返回 1 表示有效的 JSON，返回 0 表示无效的 JSON
func (co Column) Valid() gormcnm.ColumnName[int] {
	return gormcnm.ColumnName[int](
		fmt.Sprintf("JSON_VALID(%s)", co.name),
	)
}

// Set updates a JSON value at the specified path using JSON_SET, binding path and value as SQL params
// Numbers and booleans are written as JSON numbers and booleans. Quotes inside text values need no escaping.
// The value type is limited to JSON scalars and inferred from the argument, e.g. Set("price", 1099)
// Returns a GORM expression to pass as the new column value in UPDATE statements
//
// Set 使用 JSON_SET 在指定路径更新 JSON 值，路径和值都作为 SQL 参数绑定
// 数字和布尔值保留各自的 JSON 类型，文本里的引号无需转义
// 值的类型限定为 JSON 标量，并从参数自动推断，如 Set("price", 1099)
// 返回 GORM 表达式，供 UPDATE 语句用作该列的新值
func (co Column) Set[T jsonValue](path string, value T) clause.Expr {
	if reflect.TypeFor[T]().Kind() == reflect.Bool {
		return gorm.Expr("JSON_SET("+co.name+", ?, JSON(?))", jsonPath(path), strconv.FormatBool(reflect.ValueOf(value).Bool()))
	}
	return gorm.Expr("JSON_SET("+co.name+", ?, ?)", jsonPath(path), value)
}

// Remove deletes a value at the specified path using JSON_REMOVE
// Returns a Column with the delete expression, intended to be used in UPDATE statements
//
// Remove 使用 JSON_REMOVE 删除指定路径的值
// 返回包含删除表达式的 Column 用于 UPDATE 语句
func (co Column) Remove(path string) Column {
	return Column{
		name: fmt.Sprintf("JSON_REMOVE(%s, %s)", co.name, quotePath(path)),
	}
}

// AsAlias creates a column alias, intended to be used in SELECT statements
// Passing "" as the alias leaves the expression unchanged
//
// AsAlias 为 SELECT 语句创建列别名
// 别名为空时保留原表达式
func (co Column) AsAlias(alias string) string {
	return gormcnm.New[[]byte](co.name).AsAlias(alias)
}

// As works the same as AsAlias, it reads like the SQL itself: expression AS alias
//
// As 与 AsAlias 相同，读起来就跟 SQL 一样：表达式 AS 别名
func (co Column) As(alias string) string {
	return co.AsAlias(alias)
}
