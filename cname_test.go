// Package gormcnm tests demonstrate the core functions of type-safe column operations
// Validates ColumnName operations with GORM integration in an SQLite IN-MEMORY database
// Tests examine basic operations, comparisons, and SQL where generation
//
// gormcnm 测试包演示了类型安全列操作的核心功能
// 验证 ColumnName 操作与 GORM 在 SQLite 内存数据库中的集成
// 测试涵盖基础操作、比较和 SQL 查询生成
package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"gorm.io/gorm"
)

func TestColumnName_Conditions(t *testing.T) {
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
		var one Example
		require.NoError(t, db.Where(columnName.Op("=?", "abc")).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-2", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.Eq("abc")).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-3", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.BetweenAND("aba", "abd")).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-4", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.Between("aba", "abd")).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-5", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.NotBetween("aca", "azz")).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-6", func(t *testing.T) {
		var one Example
		require.ErrorIs(t, db.Where(columnName.IsNULL()).First(&one).Error, gorm.ErrRecordNotFound)
	})

	t.Run("case-7", func(t *testing.T) {
		// First sorts on the name column here, so "aaa" comes first
		// First 按主键即 name 列排序，所以先取到 "aaa"
		var one Example
		require.NoError(t, db.Where(columnName.IsNotNULL()).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-8", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(columnName.In([]string{"abc", "aaa"})).Order(columnName.Asc()).Find(&res).Error)
		require.Len(t, res, 2)
		require.Equal(t, "aaa", res[0].Name)
		require.Equal(t, "abc", res[1].Name)
		t.Log(neatjsons.S(res))
	})

	t.Run("case-9", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(columnName.NotIn([]string{"aaa", "bbb"})).Find(&res).Error)
		require.Len(t, res, 1)
		require.Equal(t, "abc", res[0].Name)
		t.Log(neatjsons.S(res))
	})
}

func TestColumnName_Qs(t *testing.T) {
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
		require.NoError(t, db.Where(columnName.Qs("=?")+" AND "+columnType.Qs("=?"), "abc", "xyz").First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestColumnName_Like(t *testing.T) {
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
		var one Example
		require.NoError(t, db.Where(columnName.Like("%b%")).First(&one).Error)
		require.Equal(t, "abc", one.Name)
		t.Log(neatjsons.S(one))
	})

	t.Run("case-2", func(t *testing.T) {
		var one Example
		require.NoError(t, db.Where(columnName.NotLike("%b%")).First(&one).Error)
		require.Equal(t, "aaa", one.Name)
		t.Log(neatjsons.S(one))
	})
}

func TestColumnName_NameAs(t *testing.T) {
	const columnName = ColumnName[string]("name")
	const studentName = ColumnName[string]("student_name")

	require.Equal(t, "name as student_name", columnName.NameAs(studentName))
	require.Equal(t, columnName.AsName(studentName), columnName.NameAs(studentName))
}

func TestColumnName_As(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "name as who", columnName.As("who"))
	require.Equal(t, columnName.AsAlias("who"), columnName.As("who"))
}

func TestColumnName_Lte(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	stmt, value := columnRank.Lte(100)
	require.Equal(t, "rank<=?", stmt)
	require.Equal(t, 100, value)
}

func TestColumnName_Lt(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	stmt, value := columnRank.Lt(100)
	require.Equal(t, "rank<?", stmt)
	require.Equal(t, 100, value)
}

func TestColumnName_Gte(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	stmt, value := columnRank.Gte(100)
	require.Equal(t, "rank>=?", stmt)
	require.Equal(t, 100, value)
}

func TestColumnName_NotEq(t *testing.T) {
	const columnName = ColumnName[string]("name")

	stmt, value := columnName.NotEq("abc")
	require.Equal(t, "name!=?", stmt)
	require.Equal(t, "abc", value)
}

func TestColumnName_EqFold(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
	}

	const columnName = ColumnName[string]("name")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "Alice@Example.com",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "bob@example.com",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		stmt, value := columnName.EqFold("alice@example.com")
		require.Equal(t, "LOWER(name)=LOWER(?)", stmt)
		require.Equal(t, "alice@example.com", value)
	})

	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(columnName.EqFold("ALICE@example.COM")).Find(&res).Error)
		require.Equal(t, []*Example{{
			Name: "Alice@Example.com",
		}}, res)
	})
}

func TestColumnName_LikeFold(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
	}

	const columnName = ColumnName[string]("name")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "Alice@Example.com",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "bob@sample.com",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		stmt, value := columnName.LikeFold("%EXAMPLE%")
		require.Equal(t, "LOWER(name) LIKE LOWER(?)", stmt)
		require.Equal(t, "%EXAMPLE%", value)
	})

	t.Run("case-2", func(t *testing.T) {
		var res []*Example
		require.NoError(t, db.Where(columnName.LikeFold("%EXAMPLE%")).Find(&res).Error)
		require.Equal(t, []*Example{{
			Name: "Alice@Example.com",
		}}, res)
	})
}

func TestColumnName_Contains(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
	}

	const columnName = ColumnName[string]("name")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "off 50% now",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "off 500 now",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "page_name",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "pageXname",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		stmt, value := columnName.Contains("50%")
		require.Equal(t, "name LIKE ? ESCAPE '!'", stmt)
		require.Equal(t, "%50!%%", value)
	})

	t.Run("case-2", func(t *testing.T) {
		// % in the text matches itself, so "off 500 now" stays out
		// 文字里的 % 按字面匹配，"off 500 now" 不会被查进来
		var res []*Example
		require.NoError(t, db.Where(columnName.Contains("off 50%")).Find(&res).Error)
		require.Equal(t, []*Example{{
			Name: "off 50% now",
		}}, res)
	})

	t.Run("case-3", func(t *testing.T) {
		// _ in the text matches itself, so "pageXname" stays out
		// 文字里的 _ 按字面匹配，"pageXname" 不会被查进来
		var res []*Example
		require.NoError(t, db.Where(columnName.Contains("e_n")).Find(&res).Error)
		require.Equal(t, []*Example{{
			Name: "page_name",
		}}, res)
	})
}

func TestColumnName_ContainsFold(t *testing.T) {
	type Example struct {
		Name string `gorm:"primary_key;type:varchar(100);"`
	}

	const columnName = ColumnName[string]("name")

	db := tests.NewMemDB(t)

	require.NoError(t, db.AutoMigrate(&Example{}))
	require.NoError(t, db.Save(&Example{
		Name: "off 50% now",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "Off 50% Now",
	}).Error)
	require.NoError(t, db.Save(&Example{
		Name: "OFF 500 NOW",
	}).Error)

	t.Run("case-1", func(t *testing.T) {
		stmt, value := columnName.ContainsFold("50%")
		require.Equal(t, "LOWER(name) LIKE LOWER(?) ESCAPE '!'", stmt)
		require.Equal(t, "%50!%%", value)
	})

	t.Run("case-2", func(t *testing.T) {
		// both cases match, while % matches just itself, so "OFF 500 NOW" stays out
		// 大小写都能匹配上，% 仍按字面匹配，"OFF 500 NOW" 不会被查进来
		var res []*Example
		require.NoError(t, db.Where(columnName.ContainsFold("OFF 50%")).Order(columnName.Name()).Find(&res).Error)
		require.Equal(t, []*Example{{
			Name: "Off 50% Now",
		}, {
			Name: "off 50% now",
		}}, res)
	})
}

func TestColumnName_Neq(t *testing.T) {
	const columnName = ColumnName[string]("name")

	stmt, value := columnName.Neq("abc")
	require.Equal(t, "name!=?", stmt)
	require.Equal(t, "abc", value)
}

func TestColumnName_IsNull(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "name IS NULL", columnName.IsNull())
	require.Equal(t, columnName.IsNULL(), columnName.IsNull())
	require.Equal(t, "name IS NOT NULL", columnName.IsNotNull())
	require.Equal(t, columnName.IsNotNULL(), columnName.IsNotNull())
}

func TestColumnName_IsTrue(t *testing.T) {
	const columnDone = ColumnName[bool]("done")

	require.Equal(t, "done IS TRUE", columnDone.IsTRUE())
	require.Equal(t, columnDone.IsTRUE(), columnDone.IsTrue())
	require.Equal(t, "done IS FALSE", columnDone.IsFALSE())
	require.Equal(t, columnDone.IsFALSE(), columnDone.IsFalse())
}

func TestColumnName_BetweenAnd(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	stmt, arg1, arg2 := columnRank.BetweenAnd(1, 9)
	require.Equal(t, "rank BETWEEN ? AND ?", stmt)
	require.Equal(t, 1, arg1)
	require.Equal(t, 9, arg2)
}

func TestColumnName_OnNe(t *testing.T) {
	const columnID = ColumnName[int]("students.id")
	const columnStudentID = ColumnName[int]("scores.student_id")

	require.Equal(t, "students.id=scores.student_id", columnID.OnEq(columnStudentID))
	require.Equal(t, "students.id!=scores.student_id", columnID.OnNe(columnStudentID))
}

func TestColumnName_RawName(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "name", columnName.RawName())
	require.Equal(t, columnName.Name(), columnName.RawName())
}
