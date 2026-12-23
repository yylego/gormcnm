// Package gormcnm tests validate core column operations including math expressions and aggregates
// Verifies ExprAdd, ExprSub, ExprMul, ExprDiv, ExprConcat, ExprReplace operations
// Tests check basic expressions, aggregation functions, and column method operations
//
// gormcnm 测试包验证核心列操作，包括数学表达式和聚合函数
// 验证 ExprAdd、ExprSub、ExprMul、ExprDiv、ExprConcat、ExprReplace 操作
// 测试涵盖基础表达式、聚合函数和列方法功能
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestColumnName_SafeCnm(t *testing.T) {
	type Example struct {
		Name   string `gorm:"primary_key;type:varchar(100);"`
		Create string `gorm:"column:create"`
	}

	const columnCreate = ColumnName[string]("create")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name:   "aaa",
		Create: "abc",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name:   "xxx",
		Create: "xyz",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name:   "uuu",
		Create: "uvw",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnCreate.SafeCnm(`""`).Eq("abc")).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-2", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnCreate.SafeCnm("`").Eq("xyz")).First(&one).Error)
		require.Equal(t, "xxx", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnCreate.SafeCnm("[]").Eq("uvw")).First(&one).Error)
		require.Equal(t, "uuu", one.Name)
		t.Log(neatjsons.S(one))
	})
	t.Run("case-4", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnCreate.SafeCnm("[-quote-]").Eq("uvw")).First(&one).Error)
		require.Equal(t, "uuu", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestColumnName_Count(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
	}

	const columnName = ColumnName[string]("name")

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
		var value int
		err := db.Model(&Example{}).Select(columnName.Count()).First(&value).Error
		require.NoError(t, err)
		require.Equal(t, 2, value)
	})
	t.Run("case-2", func(t *testing.T) {
		type resType struct {
			Cnt int64
		}
		var res resType
		err := db.Model(&Example{}).Select(columnName.CountDistinctAs("cnt")).First(&res).Error
		require.NoError(t, err)
		require.Equal(t, int64(2), res.Cnt)
	})
}

func TestColumnName_ArithmeticUpdates(t *testing.T) {
	type Example struct {
		ID     uint    `gorm:"primary_key"`
		Price  float64 `gorm:"column:price"`
		Amount int     `gorm:"column:amount"`
		Title  string  `gorm:"column:title"`
	}

	const (
		columnPrice  = ColumnName[float64]("price")
		columnAmount = ColumnName[int]("amount")
	)

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Create(&Example{
		ID:     1,
		Price:  100.0,
		Amount: 10,
		Title:  "Product",
	}).Error)

	// Addition and multiplication through UpdateColumns
	t.Run("case-1", func(t *testing.T) {
		updateMap := map[string]any{}
		name1, expression1 := columnPrice.KeAdd(10.0) // price = price + 10
		name2, expression2 := columnAmount.KeMul(2)   // amount = amount * 2
		updateMap[name1] = expression1
		updateMap[name2] = expression2

		result := db.Model(&Example{}).Where("id = ?", 1).UpdateColumns(updateMap)
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)

		var updated Example
		require.NoError(t, db.First(&updated, 1).Error)
		require.Equal(t, 110.0, updated.Price) // 100 + 10
		require.Equal(t, 20, updated.Amount)   // 10 * 2
		t.Log("updated result:", neatjsons.S(updated))
	})

	// Subtraction and division through UpdateColumns
	t.Run("case-2", func(t *testing.T) {
		updateMap := map[string]any{}
		name1, expression1 := columnPrice.KeSub(10.0) // price = price - 10
		name2, expression2 := columnAmount.KeDiv(4)   // amount = amount / 4
		updateMap[name1] = expression1
		updateMap[name2] = expression2

		result := db.Model(&Example{}).Where("id = ?", 1).UpdateColumns(updateMap)
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)

		var updated Example
		require.NoError(t, db.First(&updated, 1).Error)
		require.Equal(t, 100.0, updated.Price) // 110 - 10
		require.Equal(t, 5, updated.Amount)    // 20 / 4
		t.Log("updated result:", neatjsons.S(updated))
	})
}

func TestColumnName_NameAddExcluded(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Wins int    `gorm:"column:wins"`
	}

	const (
		columnName = ColumnName[string]("name")
		columnWins = ColumnName[int]("wins")
	)

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))

	// The first round inserts the row, the second one adds onto it
	upsert := clause.OnConflict{
		Columns: []clause.Column{{
			Name: columnName.Name(),
		}},
		DoUpdates: clause.Assignments(Kw(columnWins.NameAddExcluded()).AsMap()),
	}
	require.NoError(t, db.Clauses(upsert).Create(&Example{
		Name: "aaa",
		Wins: 2,
	}).Error)
	require.NoError(t, db.Clauses(upsert).Create(&Example{
		Name: "aaa",
		Wins: 3,
	}).Error)

	var one Example
	require.NoError(t, db.Where(columnName.Eq("aaa")).First(&one).Error)
	require.Equal(t, 5, one.Wins)
}

func TestColumnName_ConcatReplaceUpdates(t *testing.T) {
	type Example struct {
		ID      uint   `gorm:"primary_key"`
		Title   string `gorm:"column:title"`
		Mailbox string `gorm:"column:mailbox"`
	}

	const (
		columnTitle   = ColumnName[string]("title")
		columnMailbox = ColumnName[string]("mailbox")
	)

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Create(&Example{
		ID:      1,
		Title:   "Product",
		Mailbox: "alice@old-campus.edu",
	}).Error)

	// Append text to the column
	t.Run("case-1", func(t *testing.T) {
		updateMap := map[string]any{}
		name1, expression1 := columnTitle.KeConcat(" [Hot]") // title = CONCAT(title, ' [Hot]')
		updateMap[name1] = expression1

		result := db.Model(&Example{}).Where("id = ?", 1).UpdateColumns(updateMap)
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)

		var updated Example
		require.NoError(t, db.First(&updated, 1).Error)
		require.Equal(t, "Product [Hot]", updated.Title)
		t.Log("updated result:", neatjsons.S(updated))
	})

	// Replace text inside the column
	t.Run("case-2", func(t *testing.T) {
		updateMap := map[string]any{}
		name1, expression1 := columnMailbox.KeReplace("@old-campus.edu", "@new-campus.edu") // mailbox = REPLACE(mailbox, '@old-campus.edu', '@new-campus.edu')
		updateMap[name1] = expression1

		result := db.Model(&Example{}).Where("id = ?", 1).UpdateColumns(updateMap)
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)

		var updated Example
		require.NoError(t, db.First(&updated, 1).Error)
		require.Equal(t, "alice@new-campus.edu", updated.Mailbox)
		t.Log("updated result:", neatjsons.S(updated))
	})
}

func TestColumnName_AggregateOperations(t *testing.T) {
	type Example struct {
		ID    int     `gorm:"primarykey"`
		Name  string  `gorm:"type:varchar(100)"`
		Score float64 `gorm:"column:score"`
	}

	const columnScore = ColumnName[float64]("score")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Create(&Example{
		ID:    1,
		Name:  "a",
		Score: 80,
	}).Error)
	require.NoError(t, db.Create(&Example{
		ID:    2,
		Name:  "b",
		Score: 90,
	}).Error)
	require.NoError(t, db.Create(&Example{
		ID:    3,
		Name:  "c",
		Score: 100,
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		type resType struct {
			ScoreSum float64
		}
		var res resType
		require.NoError(t, db.Model(&Example{}).Select(columnScore.SumAs("score_sum")).Scan(&res).Error)
		require.Equal(t, 270.0, res.ScoreSum)
		t.Log("sum:", res.ScoreSum)
	})

	t.Run("case-2", func(t *testing.T) {
		type resType struct {
			Average float64
		}
		var res resType
		require.NoError(t, db.Model(&Example{}).Select(columnScore.AvgAs("average")).Scan(&res).Error)
		require.Equal(t, 90.0, res.Average)
		t.Log("avg:", res.Average)
	})

	t.Run("case-3", func(t *testing.T) {
		var maximum float64
		require.NoError(t, db.Model(&Example{}).Select(columnScore.Max()).Scan(&maximum).Error)
		require.Equal(t, 100.0, maximum)
		t.Log("max:", maximum)
	})

	t.Run("case-4", func(t *testing.T) {
		type resType struct {
			Maximum float64
		}
		var res resType
		require.NoError(t, db.Model(&Example{}).Select(columnScore.MaxAs("maximum")).Scan(&res).Error)
		require.Equal(t, 100.0, res.Maximum)
		t.Log("max:", res.Maximum)
	})

	t.Run("case-5", func(t *testing.T) {
		type resType struct {
			Minimum float64
		}
		var res resType
		require.NoError(t, db.Model(&Example{}).Select(columnScore.MinAs("minimum")).Scan(&res).Error)
		require.Equal(t, 80.0, res.Minimum)
		t.Log("min:", res.Minimum)
	})

	t.Run("case-6", func(t *testing.T) {
		// The plain forms come without an alias, fitting a scan into one value
		// 不带别名的写法，适合只扫描一个值
		var sum, avg, minimum float64
		require.NoError(t, db.Model(&Example{}).Select(columnScore.Sum()).Scan(&sum).Error)
		require.NoError(t, db.Model(&Example{}).Select(columnScore.Avg()).Scan(&avg).Error)
		require.NoError(t, db.Model(&Example{}).Select(columnScore.Min()).Scan(&minimum).Error)
		require.Equal(t, 270.0, sum)
		require.Equal(t, 90.0, avg)
		require.Equal(t, 80.0, minimum)
	})
}

func TestColumnName_CountDistinct(t *testing.T) {
	type Example struct {
		ID    int    `gorm:"primarykey"`
		Grade string `gorm:"type:varchar(100)"`
	}

	const columnGrade = ColumnName[string]("grade")

	db := tests.NewMemDB(t)

	// Three rows with two distinct grades, so COUNT and COUNT(DISTINCT) give different results
	// 三行数据只有两个不同的年级，COUNT 和 COUNT(DISTINCT) 结果不同
	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Create([]*Example{{
		ID:    1,
		Grade: "grade-1",
	}, {
		ID:    2,
		Grade: "grade-1",
	}, {
		ID:    3,
		Grade: "grade-2",
	}}).Error)

	var count, distinct int64
	require.NoError(t, db.Model(&Example{}).Select(columnGrade.Count()).Scan(&count).Error)
	require.NoError(t, db.Model(&Example{}).Select(columnGrade.CountDistinct()).Scan(&distinct).Error)
	require.Equal(t, int64(3), count)
	require.Equal(t, int64(2), distinct)
}

func TestColumnName_AscDesc(t *testing.T) {
	type Example struct {
		ID    int `gorm:"primary_key"`
		Group string
		Score int
	}

	const (
		columnID    = ColumnName[int]("id")
		columnGroup = ColumnName[string]("`group`")
		columnScore = ColumnName[int]("score")
	)

	db := tests.NewMemDB(t)
	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Create([]*Example{
		{
			ID:    1,
			Group: "b",
			Score: 70,
		},
		{
			ID:    2,
			Group: "a",
			Score: 90,
		},
		{
			ID:    3,
			Group: "b",
			Score: 90,
		},
		{
			ID:    4,
			Group: "a",
			Score: 60,
		},
	}).Error)

	var rows []*Example
	require.NoError(t, db.Order(columnGroup.Asc()).Order(columnScore.Desc()).Find(&rows).Error)
	var ids []int
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	require.Equal(t, []int{2, 4, 3, 1}, ids)

	// Expressions pass through without quoting, same as Ob
	// 传入表达式时保持原样、不加引号，与 Ob 一致
	expression := ColumnName[int]("score % 7")
	stmt := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(&Example{}).Order(expression.Desc()).Find(&rows)
	})
	require.Equal(t, "SELECT * FROM `examples` ORDER BY score % 7 DESC", stmt)
}

func TestColumnName_ExpressionSQL(t *testing.T) {
	const columnAmount = ColumnName[int]("amount")
	const columnTitle = ColumnName[string]("title")

	require.Equal(t, "amount + ?", columnAmount.ExprAdd(2).SQL)
	require.Equal(t, "amount - ?", columnAmount.ExprSub(2).SQL)
	require.Equal(t, "amount * ?", columnAmount.ExprMul(2).SQL)
	require.Equal(t, "amount / ?", columnAmount.ExprDiv(2).SQL)
	require.Equal(t, []any{2}, columnAmount.ExprDiv(2).Vars)
	require.Equal(t, "CONCAT(title, ?)", columnTitle.ExprConcat("-new").SQL)
	require.Equal(t, "REPLACE(title, ?, ?)", columnTitle.ExprReplace("old", "new").SQL)
	require.Equal(t, []any{"old", "new"}, columnTitle.ExprReplace("old", "new").Vars)

	name, expression := columnAmount.KeExp(columnAmount.ExprAdd(2))
	require.Equal(t, "amount", name)
	require.Equal(t, "amount + ?", expression.SQL)
}

func TestColumnName_ColumnCondition(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	require.Equal(t, QsConjunction("rank > ?"), columnRank.ColumnCondition("> ?"))
	require.Equal(t, columnRank.Qc("> ?"), columnRank.ColumnCondition("> ?"))

	qx := columnRank.ColumnConditionWithValue("> ?", 100)
	require.Equal(t, "rank > ?", qx.Qs())
	require.Equal(t, []any{100}, qx.Args())
}

func TestColumnName_CreateColumnValueMap(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	require.Equal(t, ColumnValueMap{"rank": 100}, columnRank.CreateColumnValueMap(100))
	require.Equal(t, columnRank.Kw(100), columnRank.CreateColumnValueMap(100))

	name, value := columnRank.ColumnKeyAndValue(100)
	require.Equal(t, "rank", name)
	require.Equal(t, 100, value)
}
