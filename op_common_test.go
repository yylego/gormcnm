// Package gormcnm_test provides comprehensive integration tests with gormcnm features
// Validates column operations, where generation, and GORM integration patterns
// Tests demonstrate usage scenarios with an SQLite IN-MEMORY database
//
// gormcnm_test 包为 gormcnm 功能提供全面的集成测试
// 验证列操作、查询生成和 GORM 集成模式
// 测试展示了使用 SQLite 内存数据库的实际使用场景
package gormcnm_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestColumnOperationClass_Where(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
		Rank int    `gorm:"column:rank;"`
	}

	const (
		columnName = gormcnm.ColumnName[string]("name")
		columnType = gormcnm.ColumnName[string]("type")
		columnRank = gormcnm.ColumnName[int]("rank")
	)

	operation := &gormcnm.ColumnOperationClass{}

	db := tests.NewMemDB(t)

	done.Done(db.AutoMigrate(&Example{}))
	done.Done(db.Save(&Example{
		Name: "abc",
		Type: "xyz",
		Rank: 123,
	}).Error)
	done.Done(db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
		Rank: 456,
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		result := db.Model(&Example{}).Where(
			operation.NewQx(
				columnName.Eq("abc"),
			).AND1(
				columnType.Eq("xyz"),
			).AND1(
				columnRank.Eq(123),
			).Qx3(),
		).UpdateColumns(columnRank.Kw(200).Kw(columnType.Kv("www")).Map())
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)
	})

	t.Run("case-2", func(t *testing.T) {
		stmt := db.Model(&Example{})
		qx := operation.Qx(columnName.Eq("aaa")).
			AND(operation.Qx(columnType.Eq("xxx")), operation.Qx(columnRank.Eq(456))).
			OR1(columnName.Eq("abc"))
		stmt = operation.Where(stmt, qx)
		var results []*Example
		require.NoError(t, stmt.Order(columnName.Asc()).Find(&results).Error)
		require.Len(t, results, 2)
		require.Equal(t, "aaa", results[0].Name)
		require.Equal(t, "abc", results[1].Name)
		t.Log(neatjsons.S(results))
	})

	t.Run("case-3", func(t *testing.T) {
		stmt := db.Model(&Example{})
		qx := operation.Qx(columnName.Eq("aaa")).
			AND(operation.Qx(columnType.Eq("xxx")), operation.Qx(columnRank.Eq(456)))
		stmt = operation.Where(stmt, qx)
		result := operation.UpdateColumns(stmt, operation.NewKw().Kw(columnRank.Kv(100)).Kw(columnType.Kv("uvw")))
		require.NoError(t, result.Error)
		require.Equal(t, int64(1), result.RowsAffected)
	})

	t.Run("case-4", func(t *testing.T) {
		stmt := db.Model(&Example{})
		stmt = operation.Where(stmt, operation.Qx(columnName.Eq("abc")).OR(operation.Qx(columnName.Eq("aaa"))))
		stmt = operation.OrderByColumns(stmt, columnRank.Ob("asc"))

		var examples []*Example
		result := stmt.Find(&examples)
		require.NoError(t, result.Error)
		require.Equal(t, 2, len(examples))
		require.Equal(t, 100, examples[0].Rank)
		require.Equal(t, 200, examples[1].Rank)
		t.Log(neatjsons.S(examples))
	})
}

func TestColumnOperationClass_Merge(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
		Rank int    `gorm:"column:rank;"`
	}

	const columnName = gormcnm.ColumnName[string]("name")

	operation := &gormcnm.ColumnOperationClass{}

	db := tests.NewMemDB(t)

	done.Done(db.AutoMigrate(&Example{}))
	done.Done(db.Save(&Example{
		Name: "abc",
		Type: "xyz",
		Rank: 123,
	}).Error)
	done.Done(db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
		Rank: 456,
	}).Error)

	type resType struct {
		Who string
		Cnt int64
	}

	t.Run("case-1", func(t *testing.T) {
		var results []resType
		require.NoError(t, db.Model(&Example{}).
			Group(columnName.Name()).
			Select(operation.Merge(
				columnName.AsAlias("who"),
				operation.CountAs("cnt"),
			)).
			Find(&results).Error)
		require.Equal(t, 2, len(results))
		for _, one := range results {
			t.Log(one.Who, one.Cnt)
			require.NotEmpty(t, one.Who)
			require.Positive(t, one.Cnt)
		}
	})

	t.Run("case-2", func(t *testing.T) {
		var results []resType
		require.NoError(t, db.Model(&Example{}).
			Group(columnName.Name()).
			Select(operation.Merge(
				columnName.AsAlias("who"),
				columnName.CountAs("cnt"),
			)).
			Find(&results).Error)
		require.Equal(t, 2, len(results))
		for _, one := range results {
			t.Log(one.Who, one.Cnt)
			require.NotEmpty(t, one.Who)
			require.Positive(t, one.Cnt)
		}
	})

	t.Run("case-3", func(t *testing.T) {
		var results []resType
		require.NoError(t, db.Model(&Example{}).
			Group(columnName.Name()).
			Select(operation.Merge(
				columnName.AsAlias("who"),
				columnName.CountDistinctAs("cnt"),
			)).
			Find(&results).Error)
		require.Equal(t, 2, len(results))
		for _, one := range results {
			t.Log(one.Who, one.Cnt)
			require.NotEmpty(t, one.Who)
			require.Positive(t, one.Cnt)
		}
	})
}

func TestColumnOperationClass_Count(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
		Rank int    `gorm:"column:rank;"`
	}

	operation := &gormcnm.ColumnOperationClass{}

	tests.NewDBRun(t, func(db *gorm.DB) {
		done.Done(db.AutoMigrate(&Example{}))
		done.Done(db.Save(&Example{
			Name: "abc",
			Type: "xyz",
			Rank: 123,
		}).Error)
		done.Done(db.Save(&Example{
			Name: "aaa",
			Type: "xxx",
			Rank: 456,
		}).Error)

		type resType struct {
			Cnt int64
		}

		var res resType
		require.NoError(t, db.Model(&Example{}).Select(operation.CountAs("cnt")).Find(&res).Error)
		require.Equal(t, int64(2), res.Cnt)

		var cnt int64
		require.NoError(t, db.Model(&Example{}).Select(operation.Count()).Scan(&cnt).Error)
		require.Equal(t, int64(2), cnt)
	})
}

func TestColumnOperationClass_CountCaseWhen(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
		Type string `gorm:"column:type;"`
		Rank int    `gorm:"column:rank;"`
	}

	const (
		columnName = gormcnm.ColumnName[string]("name")
		columnType = gormcnm.ColumnName[string]("type")
	)

	operation := &gormcnm.ColumnOperationClass{}

	db := tests.NewMemDB(t)

	done.Done(db.AutoMigrate(&Example{}))
	done.Done(db.Save(&Example{
		Name: "abc",
		Type: "xyz",
		Rank: 123,
	}).Error)
	done.Done(db.Save(&Example{
		Name: "aaa",
		Type: "xxx",
		Rank: 456,
	}).Error)

	type resType struct {
		Cnt int64
	}

	t.Run("case-1", func(t *testing.T) {
		var res resType
		stmt := operation.CountCaseWhenAs(columnName.Name()+"="+"'aaa'", "cnt")
		t.Log(stmt)
		require.NoError(t, db.Model(&Example{}).Select(stmt).Find(&res).Error)
		require.Equal(t, int64(1), res.Cnt)
	})

	t.Run("case-2", func(t *testing.T) {
		var res resType
		stmt := operation.CountCaseWhenAs(columnName.Name()+"="+"'aaa'"+" AND "+columnType.Name()+"="+"'xxx'", "cnt")
		t.Log(stmt)
		require.NoError(t, db.Model(&Example{}).Select(stmt).Find(&res).Error)
		require.Equal(t, int64(1), res.Cnt)
	})

	// The plain form comes without an alias
	// 不带别名的写法
	t.Run("case-3", func(t *testing.T) {
		var cnt int64
		stmt := operation.CountCaseWhen(columnType.Name() + "=" + "'xyz'")
		t.Log(stmt)
		require.NoError(t, db.Model(&Example{}).Select(stmt).Scan(&cnt).Error)
		require.Equal(t, int64(1), cnt)
	})

	t.Run("case-4", func(t *testing.T) {
		var results []*Example
		var qx = operation.NewQx(columnName.Eq("aaa")).AND1(columnType.Eq("xxx"))
		t.Log(qx.Qs())
		require.NoError(t, db.Model(&Example{}).Where(qx.Qx2()).Find(&results).Error)
		require.Len(t, results, 1)
		require.Equal(t, "aaa", results[0].Name)
	})

	t.Run("case-5", func(t *testing.T) {
		var res resType
		var qx = operation.NewQx(columnName.Eq("aaa")).AND1(columnType.Eq("xxx"))
		t.Log(qx.Qs())
		var sx = operation.CountCaseWhenQxSx(qx, "cnt")
		t.Log(sx.Qs())
		require.NoError(t, db.Model(&Example{}).Select(sx.Qx2()).Find(&res).Error)
		require.Equal(t, int64(1), res.Cnt)
	})

	t.Run("case-6", func(t *testing.T) {
		var res resType
		var qx = operation.NewQx(columnName.Eq("aaa")).AND1(columnType.Eq("xxx"))
		t.Log(qx.Qs())
		var sx = operation.CountCaseWhenQxSx(qx, "cnt")
		t.Log(sx.Qs())
		dbx := db.Model(&Example{})
		dbx = operation.Select(dbx, sx)
		require.NoError(t, dbx.Find(&res).Error)
		require.Equal(t, int64(1), res.Cnt)
	})

	// Two count statements go into one Select
	// 两个计数语句合进一次 Select
	t.Run("case-7", func(t *testing.T) {
		type twoCountsType struct {
			Cnt int64
			Num int64
		}
		var res twoCountsType
		sxCnt := operation.CountCaseWhenQxSx(operation.NewQx(columnName.Eq("aaa")), "cnt")
		sxNum := operation.CountCaseWhenQxSx(operation.NewQx(columnType.In([]string{"xxx", "xyz"})), "num")
		dbx := operation.Select(db.Model(&Example{}), sxCnt, sxNum)
		require.NoError(t, dbx.Find(&res).Error)
		require.Equal(t, int64(1), res.Cnt)
		require.Equal(t, int64(2), res.Num)
	})
}

func TestColumnOperationClass_MergeNameGroups(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	group1 := []string{"a", "b", "c"}
	group2 := []string{"d", "e", "f"}
	group3 := []string{"g", "h"}

	results := operation.MergeNameGroups(group1, group2, group3)
	require.Equal(t, "a, b, c, d, e, f, g, h", results)
	require.Equal(t, results, operation.CombineNameGroups(group1, group2, group3))
	require.Equal(t, "", operation.MergeNameGroups())
}

func TestColumnOperationClass_ColumnNames(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	const columnName = gormcnm.ColumnName[string]("name")
	const columnAge = gormcnm.ColumnName[int]("age")

	// e.g. the columns an upsert updates: clause.AssignmentColumns(cls.ColumnNames(cls.Name, cls.Age))
	// 例如 upsert 要更新的列：clause.AssignmentColumns(cls.ColumnNames(cls.Name, cls.Age))
	require.Equal(t, []string{"name", "age"}, operation.ColumnNames(columnName, columnAge))
}

func TestColumnOperationClass_ClauseColumns(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	const columnCode = gormcnm.ColumnName[string]("code")
	const columnDate = gormcnm.ColumnName[string]("date")

	// e.g. the conflict target of an upsert: clause.OnConflict{Columns: cls.ClauseColumns(cls.Code, cls.Date)}
	// 例如 upsert 的冲突列：clause.OnConflict{Columns: cls.ClauseColumns(cls.Code, cls.Date)}
	require.Equal(t, []clause.Column{{
		Name: "code",
	}, {
		Name: "date",
	}}, operation.ClauseColumns(columnCode, columnDate))
}

func TestColumnOperationClass_CombineColumnNames(t *testing.T) {
	const (
		columnName = gormcnm.ColumnName[string]("name")
		columnRank = gormcnm.ColumnName[int]("rank")
	)

	operation := &gormcnm.ColumnOperationClass{}

	require.Equal(t, "name, rank", operation.CombineColumnNames(columnName, columnRank))
	require.Equal(t, "name, students.rank", operation.MergeNames(columnName, columnRank.TN("students")))
}

func TestColumnOperationClass_CombineExpressions(t *testing.T) {
	const columnName = gormcnm.ColumnName[string]("name")

	operation := &gormcnm.ColumnOperationClass{}

	require.Equal(t, "name as who, COUNT(*) as cnt", operation.CombineExpressions(columnName.As("who"), operation.CountAs("cnt")))
	require.Equal(t, operation.CombineExpressions("a", "b"), operation.Merge("a", "b"))
}

func TestColumnOperationClass_CombineSelectStatements(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	sxCnt := operation.Sx("COUNT(CASE WHEN (name=?) THEN 1 END) as cnt", "aaa")
	sxNum := operation.CreateSelect("COUNT(CASE WHEN (type=?) THEN 1 END) as num", "xxx")

	sx := operation.CombineSelectStatements(sxCnt, sxNum)
	require.Equal(t, "COUNT(CASE WHEN (name=?) THEN 1 END) as cnt, COUNT(CASE WHEN (type=?) THEN 1 END) as num", sx.Qs())
	require.Equal(t, []any{"aaa", "xxx"}, sx.Args())

	same := operation.MergeSelects(sxCnt, sxNum)
	require.Equal(t, sx.Qs(), same.Qs())
	require.Equal(t, sx.Args(), same.Args())
}

func TestColumnOperationClass_CreateCondition(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	qx := operation.CreateCondition("name=?", "abc")
	require.Equal(t, "name=?", qx.Qs())
	require.Equal(t, []any{"abc"}, qx.Args())
}

func TestColumnOperationClass_NewColumnValueMap(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	require.Equal(t, gormcnm.ColumnValueMap{"rank": 100}, operation.NewColumnValueMap().Kw("rank", 100))
	require.Equal(t, gormcnm.ColumnValueMap{"rank": 100}, operation.CreateColumnValueMap("rank", 100))
	require.Equal(t, gormcnm.ColumnValueMap{"rank": 100}, operation.Kw("rank", 100))
}

func TestColumnOperationClass_NewSx(t *testing.T) {
	operation := &gormcnm.ColumnOperationClass{}

	sx := operation.NewSx("COUNT(CASE WHEN (name=?) THEN 1 END) as cnt", "aaa")
	require.Equal(t, "COUNT(CASE WHEN (name=?) THEN 1 END) as cnt", sx.Qs())
	require.Equal(t, []any{"aaa"}, sx.Args())
}

func TestColumnOperationClass_OK(t *testing.T) {
	const columnName = gormcnm.ColumnName[string]("name")

	operation := &gormcnm.ColumnOperationClass{}

	// OK opens a compact scope, the variables inside exist just within the block
	// OK 开一个紧凑的作用域，里面的变量只在这一块里有效
	if stmt, value := columnName.Eq("abc"); operation.OK() {
		require.Equal(t, "name=?", stmt)
		require.Equal(t, "abc", value)
	}
}

func TestColumnOperationClass_INNERJOIN(t *testing.T) {
	const (
		columnStudentID = gormcnm.ColumnName[int]("scores.student_id")
		columnID        = gormcnm.ColumnName[int]("students.id")
	)

	operation := &gormcnm.ColumnOperationClass{}

	require.Equal(t, "LEFT JOIN scores ON scores.student_id=students.id", operation.LEFTJOIN("scores").On(columnStudentID.OnEq(columnID)))
	require.Equal(t, "RIGHT JOIN scores ON scores.student_id=students.id", operation.RIGHTJOIN("scores").On(columnStudentID.OnEq(columnID)))
	require.Equal(t, "INNER JOIN scores ON scores.student_id=students.id", operation.INNERJOIN("scores").On(columnStudentID.OnEq(columnID)))
}

func TestColumnOperationClass_CROSSJOIN(t *testing.T) {
	type Style struct {
		Name string `gorm:"primaryKey"`
	}
	type Size struct {
		Code string `gorm:"primaryKey"`
	}

	db := tests.NewMemDB(t)
	require.NoError(t, db.AutoMigrate(&Style{}, &Size{}))
	require.NoError(t, db.Create(&[]*Style{{
		Name: "blue",
	}, {
		Name: "red",
	}}).Error)
	require.NoError(t, db.Create(&[]*Size{{
		Code: "L",
	}, {
		Code: "M",
	}}).Error)

	operation := &gormcnm.ColumnOperationClass{}

	// A cross join pairs each row with each row, so it takes no condition
	// 交叉连接把两张表的每一行两两配对，不需要条件
	join := operation.CROSSJOIN("sizes").On()
	require.Equal(t, "CROSS JOIN sizes", join)

	var names []string
	require.NoError(t, db.Table("styles").Select("styles.name || '-' || sizes.code").Joins(join).Order("styles.name, sizes.code").Scan(&names).Error)
	require.Equal(t, []string{"blue-L", "blue-M", "red-L", "red-M"}, names)
}
