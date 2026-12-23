// Package gormcnm tests validate SELECT statement building and column selection
// Verifies SelectStatement features with GORM Select clauses
// Tests examine column selection, aggregation functions, and SQL execution
//
// gormcnm 测试包验证 SELECT 语句构建和列选择
// 验证 SelectStatement 功能与 GORM Select 子句
// 测试涵盖列选择、聚合函数和查询执行
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"gorm.io/gorm"
)

func TestSelectStatement_Combine(t *testing.T) {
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

		type Result struct {
			Name string
			Mark int
		}

		selectStatement := NewSelectStatement(columnName.Name()).Combine(NewSx(columnRank.AsAlias("mark")))

		var results []*Result
		// rank is selected with the alias mark, so the results scan into Result.Mark
		// rank 列以别名 mark 选出，结果扫描到 Result.Mark
		require.NoError(t, db.Model(&Example{}).Select(selectStatement.Qx0()).Order(columnRank.Ob("desc").Ox()).Find(&results).Error)
		t.Log(neatjsons.S(results))

		require.Len(t, results, 2)
		require.Equal(t, "aaa", results[0].Name)
		require.Equal(t, 101, results[0].Mark)
		require.Equal(t, "abc", results[1].Name)
		require.Equal(t, 100, results[1].Mark)
	})
}
