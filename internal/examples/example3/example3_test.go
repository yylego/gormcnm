// Package example3 demonstrates advanced table join operations using gormcnm
// Auto generates complex SQL joins with type-safe column operations
// Tests compare handwritten SQL with equivalent queries built using gormcnm
//
// example3 包演示了使用 gormcnm 的高级表连接操作
// 自动生成具有类型安全列操作的复杂 SQL 连接
// 测试比较传统 SQL 与 gormcnm 生成的等效查询
package example3

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormcnm/gormcnmstub"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/neatjson/neatjsons"
	"gorm.io/gorm"
)

type StudentScore struct {
	StudentID   uint
	StudentName string
	ScoreID     uint
	ScorePoints float64
}

func TestExample(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		done.Done(db.AutoMigrate(&Student{}, &Score{}))

		students := []Student{
			{
				ID:   1,
				Name: "Alice",
			},
			{
				ID:   2,
				Name: "Bob",
			},
		}
		scores := []Score{
			{
				ID:        1,
				StudentID: 1,
				Points:    85,
			},
			{
				ID:        2,
				StudentID: 1,
				Points:    92,
			},
			{
				ID:        3,
				StudentID: 2,
				Points:    78,
			},
		}
		done.Done(db.Create(&students).Error)
		done.Done(db.Create(&scores).Error)

		expectedText := neatjsons.S(selectFunc(t, db))
		//使用第一种方案，确保两者结果相同
		require.Equal(t, expectedText, neatjsons.S(selectFunc1(t, db)))
		//使用第二种方案，确保两者结果相同
		require.Equal(t, expectedText, neatjsons.S(selectFunc2(t, db)))
		//使用第三种方案，确保两者结果相同
		require.Equal(t, expectedText, neatjsons.S(selectFunc3(t, db)))
	})
}

// 这是比较常规的逻辑
func selectFunc(t *testing.T, db *gorm.DB) []*StudentScore {
	var results []*StudentScore
	require.NoError(t, db.Table("students").
		Select("students.id as student_id, students.name as student_name, scores.id as score_id, scores.points as score_points").
		Joins("left join scores on scores.student_id = students.id").
		Order("students.id asc, scores.id asc").
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}

// 这是使用名称的逻辑
func selectFunc1(t *testing.T, db *gorm.DB) []*StudentScore {
	student := &Student{}
	studentColumns := student.Columns()
	score := &Score{}
	scoreColumns := score.Columns()

	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.TB(student).AsAlias("student_id"),
			studentColumns.Name.TB(student).AsAlias("student_name"),
			scoreColumns.ID.TB(score).AsAlias("score_id"),
			scoreColumns.Points.TB(score).AsAlias("score_points"),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.TB(score).Eq(studentColumns.ID.TB(student)))).
		Order(studentColumns.ID.TB(student).Ob("asc").Ob(scoreColumns.ID.TB(score).Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}

// 这是使用名称的逻辑
func selectFunc2(t *testing.T, db *gorm.DB) []*StudentScore {
	student := &Student{}
	studentColumns := student.Columns()
	score := &Score{}
	scoreColumns := score.Columns()

	//这是使用名称的逻辑
	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.WithTable(student).AsName(gormcnm.New[uint]("student_id")),
			studentColumns.Name.WithTable(student).AsName("student_name"),
			scoreColumns.ID.WithTable(score).AsName(gormcnm.New[uint]("score_id")),
			scoreColumns.Points.WithTable(score).AsName("score_points"),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.WithTable(score).Eq(studentColumns.ID.WithTable(student)))).
		Order(studentColumns.ID.WithTable(student).Ob("asc").Ob(scoreColumns.ID.WithTable(score).Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}

func selectFunc3(t *testing.T, db *gorm.DB) []*StudentScore {
	student := &Student{}
	studentColumns := student.Columns()
	score := &Score{}
	scoreColumns := score.Columns()

	studentScore := &StudentScore{}

	//这是使用名称的逻辑
	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.TC(student).AsName(gormcnm.Cnm(studentScore.StudentID, "student_id")),
			studentColumns.Name.TC(student).AsName(gormcnm.Cnm(studentScore.StudentName, "student_name")),
			scoreColumns.ID.TC(score).AsName(gormcnm.Cnm(studentScore.ScoreID, "score_id")),
			scoreColumns.Points.TC(score).AsName(gormcnm.Cnm(studentScore.ScorePoints, "score_points")),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.TC(score).Eq(studentColumns.ID.TC(student)))).
		Order(studentColumns.ID.TC(student).Ob("asc").Ob(scoreColumns.ID.TC(score).Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}
