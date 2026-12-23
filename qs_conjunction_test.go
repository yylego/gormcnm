// Package gormcnm tests validate conjunctions in complex WHERE clauses
// Verifies QsConjunction with AND, OR, NOT conditions
// Checks basic conjunctions, nested conditions, and SQL statement composition
//
// gormcnm 测试包验证查询语句连接词操作，用于复杂的 WHERE 子句
// 验证 QsConjunction 功能，包含 AND、OR、NOT 逻辑运算符
// 测试涵盖基础连接词、嵌套条件和 SQL 语句组合
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"gorm.io/gorm"
)

func TestQsConjunction_AND(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnType = ColumnName[string]("type")
	)

	db := tests.NewMemDB(t)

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
		require.NoError(t, db.Where(columnName.Qc("=?").AND(columnType.Qc("=?")).Qs(), "abc", "xyz").First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		stmt := columnName.Qc("=?").
			OR(columnName.Qc("=?"), columnName.Qc("=?")).
			AND(columnName.Qc("IS NOT NULL"), columnType.Qc("IS NOT NULL")).
			Qs()
		require.NoError(t, db.Where(stmt, "abc", "aaa", "bbb").Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})

	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.Qc("=?").NOT().Qs(), "abc").First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestQsConjunction_AND_2(t *testing.T) {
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

		{
			var one Example
			require.NoError(t, db.Where(columnName.Qc("=?").AND(columnType.Qc("=?")).Qs(), "abc", "xyz").First(&one).Error)
			require.Equal(t, "abc", one.Name)
			t.Log(neatjsons.S(one))
		}
	})
}

func TestNewQsConjunction(t *testing.T) {
	require.Equal(t, QsConjunction("name = ?"), NewQsConjunction("name = ?"))
	require.Equal(t, NewQsConjunction("name = ?"), NewQs("name = ?"))
}

func TestQsConjunction_Qx(t *testing.T) {
	qx := NewQs("name IS NOT NULL").Qx()
	require.Equal(t, "name IS NOT NULL", qx.Qs())
	require.Empty(t, qx.Args())
}

func TestQsConjunction_Value(t *testing.T) {
	// Passing a QsConjunction to db.Where as is, without .Qs(), ends up here and panics on purpose
	// 把 QsConjunction 不加 .Qs() 直接传给 db.Where 会走到这里，故意 panic 提醒改调用处
	require.PanicsWithValue(t, valueIsNotCallable, func() {
		rese.V1(NewQs("name = ?").Value())
	})
}
