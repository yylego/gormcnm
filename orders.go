// Package gormcnm provides ORDER BY statement building operations with flexible sorting patterns
// Auto creates Ordering instances with ASC/DESC direction support and combination logic
// Supports building complex sorting clauses with multiple columns and GORM integration
//
// gormcnm 包提供 ORDER BY 语句构建操作，具有灵活的排序模式
// 自动创建 Ordering 实例，支持 ASC/DESC 方向和组合逻辑
// 支持构建多列的复杂排序子句，具有 GORM 集成
package gormcnm

import "gorm.io/gorm"

// Ordering holds an ORDER BY fragment such as "name ASC , id DESC", built through ColumnName.Ob and combined through Ordering.Ob.
// Ordering 表示一段 ORDER BY 排序规则，如 "name ASC , id DESC"，由 ColumnName.Ob 创建、用 Ordering.Ob 组合。
type Ordering string

// Ob concatenates the current Ordering with the next one, forming a combined ordering string.
// Ob 将当前的 Ordering 与下一个 Ordering 连接，形成一个组合的排序字符串。
func (ob Ordering) Ob(next Ordering) Ordering {
	return ob + " , " + next
}

// Ox converts the Ordering to a string. Note that if the type is not specific, GORM's logic could ignore it.
// Ox 将 Ordering 转换为字符串。请注意，如果类型不明确，它可能会被 GORM 的逻辑忽略。
// This is an unavoidable limitation due to GORM's handling of the Order field logic.
// 这是由于 GORM 对 Order 字段逻辑的处理所造成的无法避免的限制。
// Developers might forget to convert this to a string before passing it to GORM, so it is important to do this step.
// 开发者可能会忘记在传递给 GORM 之前将其转换为字符串，因此需要记住这一点。
// There is no elegant solution to this limitation now, but it should work fine in most cases.
// 现在没有优雅的解决方案，但在大多数情况下应该没有问题。
func (ob Ordering) Ox() string {
	return string(ob)
}

// Orders converts the Ordering to a string. Note that if the type is not specific, GORM's logic could ignore it.
// Orders 将 Ordering 转换为字符串。请注意，如果类型不明确，它可能会被 GORM 的逻辑忽略。
func (ob Ordering) Orders() string {
	return string(ob)
}

// Scope converts the Ordering to a GORM ScopeFunction used with db.Scopes().
// It applies the ordering that Ordering defines to the GORM select.
// Scope 将 Ordering 转换为 GORM 的 ScopeFunction，以便被 db.Scopes() 调用。
// 它将 Ordering 定义的排序规则应用于 GORM 查询。
func (ob Ordering) Scope() ScopeFunction {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order(string(ob))
	}
}
