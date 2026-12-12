// Package gormcnm builds column-value maps used in GORM update and batch operations
// Manages column-value mappings passed to Updates and UpdateColumns
// Supports building dynamic update maps with type-safe column assignments
//
// gormcnm 提供列值映射操作，用于 GORM 更新和批量操作
// 自动管理 Updates 和 UpdateColumns 操作的列值映射
// 支持构建动态更新映射，具备类型安全的列赋值
package gormcnm

// ColumnValueMap maps column names to values used in GORM updates.
// Pass the map to gormrepo.UpdatesM as is. Use AsMap() with gormrepo.Updates and GORM's db.Updates.
// Kw() supports chaining; passing ColumnName.Kv() results checks the value type before adding it to the map.
//
// ColumnValueMap 是一个用于 GORM 更新逻辑的映射类型，用于表示列与值的对应关系表。
// gormrepo.UpdatesM 可以直接接收。传给 gormrepo.Updates 或 GORM 的 db.Updates 时请调用 AsMap()。
// Kw() 支持链式调用；传递 ColumnName.Kv() 的结果时，会先检查值的类型再添加到映射中。
//
// Usage with gormrepo.Updates (requires AsMap() conversion):
// 使用 gormrepo.Updates 时（需要 AsMap() 转换）：
//
//	repo.Updates(where, func(cls *AccountColumns) map[string]any {
//	    return cls.
//	        Kw(cls.Nickname.Kv(newNickname)).
//	        Kw(cls.Password.Kv(newPassword)).
//	        AsMap() // Convert to map[string]any // 转换为 map[string]any 类型
//	})
//
// Usage with gormrepo.UpdatesM (no AsMap() needed):
// 使用 gormrepo.UpdatesM 时（无需 AsMap()）：
//
//	repo.UpdatesM(where, func(cls *AccountColumns) gormcnm.ColumnValueMap {
//	    return cls.
//	        Kw(cls.Nickname.Kv(newNickname)).
//	        Kw(cls.Password.Kv(newPassword))
//	    // No AsMap() needed! // 不需要 AsMap()！
//	})
type ColumnValueMap map[string]any

// NewKw initializes a new ColumnValueMap.
// NewKw 初始化一个新的 ColumnValueMap。
func NewKw() ColumnValueMap {
	return make(ColumnValueMap)
}

// Kw creates a new ColumnValueMap holding the given column name and value.
// Kw 创建一个新的 ColumnValueMap 并添加一个键值对。
func Kw(columnName string, value any) ColumnValueMap {
	return NewKw().Kw(columnName, value)
}

// Kw assigns a value to a column name in ColumnValueMap and supports chaining.
// Kw 向 ColumnValueMap 添加键值对并支持链式调用。
func (mp ColumnValueMap) Kw(columnName string, value any) ColumnValueMap {
	mp[columnName] = value
	return mp
}

// Kws exposes ColumnValueMap as map[string]any accepted in GORM updates.
// Required when using gormrepo.Updates, not needed when using gormrepo.UpdatesM.
// Use AsMap() instead: its name states the conversion and avoids naming conflicts.
//
// Kws 将 ColumnValueMap 转换为 GORM 的 map[string]any。
// 使用 gormrepo.Updates 时需要调用，使用 gormrepo.UpdatesM 时不需要。
// 推荐使用 AsMap()，语义更明确且不易与其他名称冲突。
func (mp ColumnValueMap) Kws() map[string]any {
	return mp.AsMap()
}

// Map returns the same map as map[string]any, the form accepted in GORM updates.
// Required when using gormrepo.Updates, not needed when using gormrepo.UpdatesM.
// AsMap() is recommended: its name states the conversion and avoids naming conflicts.
//
// Map 将 ColumnValueMap 转换为 map[string]any。
// 使用 gormrepo.Updates 时需要调用，使用 gormrepo.UpdatesM 时不需要。
// 推荐使用 AsMap()，语义更明确且不易与其他名称冲突。
func (mp ColumnValueMap) Map() map[string]any {
	return mp.AsMap()
}

// AsMap exposes ColumnValueMap as map[string]any accepted in GORM updates.
// Required when using gormrepo.Updates, not needed when using gormrepo.UpdatesM.
// This is the recommended conversion method; its name states the conversion.
//
// AsMap 将 ColumnValueMap 转换为 map[string]any。
// 使用 gormrepo.Updates 时需要调用，使用 gormrepo.UpdatesM 时不需要。
// 这是推荐的转换方法，语义清晰明确。
func (mp ColumnValueMap) AsMap() map[string]any {
	return mp
}

// ToMap returns the map in the map[string]any form accepted in GORM updates.
// Required when using gormrepo.Updates, not needed when using gormrepo.UpdatesM.
// AsMap() is recommended to state the conversion and avoid naming conflicts.
//
// ToMap 将 ColumnValueMap 转换为 map[string]any。
// 使用 gormrepo.Updates 时需要调用，使用 gormrepo.UpdatesM 时不需要。
// 推荐使用 AsMap()，语义更明确且不易与其他名称冲突。
func (mp ColumnValueMap) ToMap() map[string]any {
	return mp.AsMap()
}
