// Package gormcnm tests validate COALESCE and IFNULL operations for NULL-safe aggregates
// Auto verifies CoalesceNonNullGuardian functionality with SUM, AVG, MAX, MIN operations
// Tests cover NULL value protection, default value handling, and MySQL/standard SQL compatibility
//
// gormcnm 测试包验证 COALESCE 和 IFNULL 操作，实现 NULL 安全的聚合函数
// 自动验证 CoalesceNonNullGuardian 功能，包含 SUM、AVG、MAX、MIN 操作
// 测试涵盖 NULL 值保护、默认值处理和 MySQL/标准 SQL 兼容性
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/rese"
)

func TestCoalesceNonNullGuardian_Func(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Rank int    `gorm:"column:rank;"`
	}

	const columnRank = ColumnName[int]("rank")

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "aaa",
		Rank: 123,
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "bbb",
		Rank: 456,
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var value int
		err := db.Model(&Example{}).Select(columnRank.IFNULLFN().Max()).First(&value).Error
		require.NoError(t, err)
		require.Equal(t, 456, value)
	})

	t.Run("case-2", func(t *testing.T) {
		var value int
		err := db.Model(&Example{}).Select(columnRank.COALESCE().Max()).First(&value).Error
		require.NoError(t, err)
		require.Equal(t, 456, value)
	})
	t.Run("case-3", func(t *testing.T) {
		type resType struct {
			Value int
		}
		var res resType
		err := db.Model(&Example{}).Select(columnRank.COALESCE().MinAs("value")).First(&res).Error
		require.NoError(t, err)
		require.Equal(t, 123, res.Value)
	})
	t.Run("case-4", func(t *testing.T) {
		type resType struct {
			Value int
		}
		var res resType
		err := db.Model(&Example{}).Select(columnRank.COALESCE().SumAs("value")).First(&res).Error
		require.NoError(t, err)
		require.Equal(t, 579, res.Value)
	})
	t.Run("case-5", func(t *testing.T) {
		var value float64
		err := db.Model(&Example{}).Select(columnRank.COALESCE().Avg()).First(&value).Error
		require.NoError(t, err)
		require.Equal(t, 289.5, value)
	})
	t.Run("sum-and-min", func(t *testing.T) {
		var sum, minimum int
		require.NoError(t, db.Model(&Example{}).Select(columnRank.COALESCE().Sum()).First(&sum).Error)
		require.NoError(t, db.Model(&Example{}).Select(columnRank.COALESCE().Min()).First(&minimum).Error)
		require.Equal(t, 579, sum)
		require.Equal(t, 123, minimum)
	})
	t.Run("max-as-and-avg-as", func(t *testing.T) {
		type resType struct {
			High    int
			Average float64
		}
		var res resType
		err := db.Model(&Example{}).Select(columnRank.COALESCE().MaxAs("high") + ", " + columnRank.COALESCE().AvgAs("average")).First(&res).Error
		require.NoError(t, err)
		require.Equal(t, resType{High: 456, Average: 289.5}, res)
	})
}

func TestCoalesceNonNullGuardian_Func_NoRows(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Rank int    `gorm:"column:rank;"`
	}

	const columnRank = ColumnName[int]("rank")

	db := tests.NewMemDB(t)
	defer rese.F0(rese.P1(db.DB()).Close)

	// A table with no rows: the aggregate is NULL, COALESCE turns it into the default value
	// 空表：聚合结果是 NULL，COALESCE 把它换成默认值
	require.NoError(t, db.AutoMigrate(&Example{}))

	t.Run("blank-default-is-zero", func(t *testing.T) {
		var value int
		require.NoError(t, db.Model(&Example{}).Select(columnRank.COALESCE().Func("MAX", "")).First(&value).Error)
		require.Equal(t, 0, value)
	})
	t.Run("custom-function-and-default", func(t *testing.T) {
		var value int
		require.NoError(t, db.Model(&Example{}).Select(columnRank.COALESCE().Func("MAX", "-1")).First(&value).Error)
		require.Equal(t, -1, value)
	})
	t.Run("custom-function-default-and-alias", func(t *testing.T) {
		type resType struct {
			Low int
		}
		var res resType
		require.NoError(t, db.Model(&Example{}).Select(columnRank.COALESCE().FuncAs("MIN", "-1", "low")).First(&res).Error)
		require.Equal(t, -1, res.Low)
	})
}

func TestNewCoalesceNonNullGuardian(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	require.Equal(t, "COALESCE(SUM(rank), 0)", NewCoalesceNonNullGuardian("COALESCE", "rank").Sum())
	require.Equal(t, columnRank.COALESCE().Sum(), NewCoalesceNonNullGuardian("COALESCE", "rank").Sum())
	require.Equal(t, "IFNULL(MAX(rank), 0)", columnRank.IFNULLFN().Max())
}
