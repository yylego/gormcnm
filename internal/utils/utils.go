// Package utils supports GORM column operations
// Dereferences *T values and supplies zero values
// Appends SQL aliases to column expressions
//
// utils 包提供跨 GORM 列操作使用的实用函数和辅助工具
// 处理指针解引用和零值
// 为列表达式添加 SQL 别名
package utils

import (
	"github.com/yylego/tern"
)

// Dereference returns the value that v points to, and the zero value of T when v points to nothing
// Dereference 给任何地址取值，当是空地址时返回 zero 即类型默认的零值
func Dereference[T any](v *T) T {
	if v != nil {
		return *v
	}
	return Zero[T]()
}

func Zero[T any]() T {
	var zero T
	return zero
}

// AppendAliasToColumn appends an alias to a column statement, giving text such as "COUNT(*) as cnt"
// The statement stays unchanged when alias is ""
// AppendAliasToColumn 为列语句设置别名，返回类似 "COUNT(*) as cnt" 的格式
// 如果提供了别名就自动添加，否则返回原始语句
func AppendAliasToColumn(stmt string, alias string) string {
	return tern.BVV(alias != "", stmt+" as "+alias, stmt)
}
