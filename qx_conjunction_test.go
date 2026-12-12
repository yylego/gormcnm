// Package gormcnm tests validate conjunctions with bound arguments
// Verifies how QxConjunction combines statements and arguments
// Checks AND, OR combinations, bound arguments, and GORM WHERE clause integration
//
// gormcnm 测试包验证查询连接词操作，具备参数绑定功能
// 自动验证 QxConjunction 功能，包含语句和参数管理
// 测试涵盖 AND、OR 组合、参数绑定和 GORM WHERE 子句集成
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"gorm.io/gorm"
)

func TestQxConjunction_QsArgs(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "abc",
		Type: "xyz",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var one Example
		qx := columnName.Qx("=?", "abc").AND(columnType.Qx("=?", "xyz"))
		t.Log(qx.Qs())
		t.Log(qx.Args())
		require.NoError(t, db.Where(qx.Qs(), qx.Args()...).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		qx := columnName.Qx("=?", "abc").OR(columnName.Qx("=?", "aaa"))
		t.Log(qx.Qs())
		t.Log(qx.Args())
		require.NoError(t, db.Where(qx.Qs(), qx.Args()...).Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})
	t.Run("case-3", func(t *testing.T) {
		var one Example
		qx := columnName.Qx("=?", "abc").NOT()
		t.Log(qx.Qs())
		t.Log(qx.Args())
		require.NoError(t, db.Where(qx.Qs(), qx.Args()...).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestQxConjunction_QxN(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "abc",
		Type: "xyz",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.Qx("=?", "abc").AND(columnType.Qx("=?", "xyz")).Qx2()).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(columnName.Qx("=?", "abc").OR(columnName.Qx("=?", "aaa")).Qx2()).Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})
	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.Qx("=?", "abc").NOT().Qx1()).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestNewQx(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "abc",
		Type: "xyz",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(NewQx(columnName.Eq("abc")).AND(NewQx(columnType.Eq("xyz"))).Qx2()).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(NewQx(columnName.Eq("abc")).OR(NewQx(columnName.Eq("aaa"))).Qx2()).Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})
	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(NewQx(columnName.Eq("abc")).NOT().Qx1()).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestQx(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "abc",
		Type: "xyz",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(Qx(columnName.Eq("abc")).AND(Qx(columnType.Eq("xyz"))).Qx2()).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(Qx(columnName.Eq("abc")).OR(Qx(columnName.Eq("aaa"))).Qx2()).Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})
	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(Qx(columnName.Eq("abc")).NOT().Qx1()).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestQxConjunction_Between(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	tests.NewDBRun(t, func(db *gorm.DB) {
		require.NoError(t, db.AutoMigrate(&Example{}))
		require.NoError(t, db.Save(&Example{
			Name: "abc",
			Type: "xyz",
		}).Error)
		require.NoError(t, db.Save(&Example{
			Name: "aaa",
			Type: "xxx",
		}).Error)

		var one Example
		require.NoError(t, db.Where(Qx(columnName.BetweenAND("aba", "abd")).
			AND(Qx(columnType.IsNotNULL())).Qx2()).
			First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestNewQxConjunction(t *testing.T) {
	qx := NewQxConjunction("name=? AND type=?", "abc", "xyz")
	require.Equal(t, "name=? AND type=?", qx.Qs())
	require.Equal(t, []any{"abc", "xyz"}, qx.Args())
}

func TestQxConjunction_OR1(t *testing.T) {
	const columnName = ColumnName[string]("name")

	qx := NewQx(columnName.Eq("abc")).OR1(columnName.Eq("aaa"))
	require.Equal(t, "((name=?) OR (name=?))", qx.Qs())
	require.Equal(t, []any{"abc", "aaa"}, qx.Args())
}
