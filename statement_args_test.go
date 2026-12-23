// Package gormcnm tests validate statement and arguments tuple operations
// Verifies statementArgumentsTuple features with SQL statement and argument management
// Tests examine driver.Valuer implementation, argument binding, and GORM queries integration
//
// gormcnm 测试包验证语句和参数元组操作
// 验证 statementArgumentsTuple 功能，包含 SQL 语句和参数管理
// 测试涵盖 driver.Valuer 实现、参数绑定和 GORM 查询集成
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/rese"
	"gorm.io/gorm"
)

func Test_statementArgumentsTuple_Qx1(t *testing.T) {
	oneItem := newStatementArgumentsTuple("name=?", []any{"abc"})
	stmt, arg0 := oneItem.Qx1()
	require.Equal(t, "name=?", stmt)
	require.Equal(t, "abc", arg0)
}

func Test_statementArgumentsTuple_Qx2(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Rank int    `gorm:"column:rank;"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnRank = ColumnName[int]("rank")
	)

	tests.NewDBRun(t, func(db *gorm.DB) {
		require.NoError(t, db.AutoMigrate(&Example{}))
		require.NoError(t, db.Save(&Example{
			Name: "abc",
			Rank: 100,
		}).Error)
		require.NoError(t, db.Save(&Example{
			Name: "aaa",
			Rank: 101,
		}).Error)

		stmtItem := newStatementArgumentsTuple(columnName.Name()+"=?"+" AND "+columnRank.Name()+"=?", []any{"abc", 100})
		stmt, arg1, arg2 := stmtItem.Qx2()
		require.Equal(t, "name=? AND rank=?", stmt)
		require.Equal(t, "abc", arg1)
		require.Equal(t, 100, arg2)

		var count int64
		require.NoError(t, db.Model(&Example{}).Where(stmtItem.Qx2()).Count(&count).Error)
		require.Equal(t, int64(1), count)

		var example Example
		require.NoError(t, db.Where(stmtItem.Qx2()).First(&example).Error)
		require.Equal(t, "abc", example.Name)
		require.Equal(t, 100, example.Rank)
	})
}

// Test_statementArgumentsTuple_QxN checks Qx0 and Qx4 give back the statement and the arguments in sequence
// Test_statementArgumentsTuple_QxN 检查 Qx0 和 Qx4 按顺序返回语句和参数
func Test_statementArgumentsTuple_QxN(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, "name IS NULL", newStatementArgumentsTuple("name IS NULL", nil).Qx0())
	})

	t.Run("case-2", func(t *testing.T) {
		stmt, arg1, arg2, arg3, arg4 := newStatementArgumentsTuple("a=? AND b=? AND c=? AND d=?", []any{1, 2, 3, 4}).Qx4()
		require.Equal(t, "a=? AND b=? AND c=? AND d=?", stmt)
		require.Equal(t, 1, arg1)
		require.Equal(t, 2, arg2)
		require.Equal(t, 3, arg3)
		require.Equal(t, 4, arg4)
	})
}

func Test_statementArgumentsTuple_Value(t *testing.T) {
	// Passing a QxConjunction to db.Where as is, without .Qx1() and the like, ends up here and panics on purpose
	// 把 QxConjunction 不加 .Qx1() 这类展开直接传给 db.Where 会走到这里，故意 panic 提醒改调用处
	require.PanicsWithValue(t, valueIsNotCallable, func() {
		rese.V1(NewQx("name=?", "abc").Value())
	})
}
