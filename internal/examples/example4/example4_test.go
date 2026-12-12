package example4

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
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))

	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.AsAlias("student_id"),
			studentColumns.Name.AsAlias("student_name"),
			scoreColumns.ID.AsAlias("score_id"),
			scoreColumns.Points.AsAlias("score_points"),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Order(studentColumns.ID.Ob("asc").Ob(scoreColumns.ID.Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}

// 这是使用名称的逻辑
func selectFunc2(t *testing.T, db *gorm.DB) []*StudentScore {
	student := &Student{}
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))

	//这是使用名称的逻辑
	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.AsName(gormcnm.New[uint]("student_id")),
			studentColumns.Name.AsName("student_name"),
			scoreColumns.ID.AsName(gormcnm.New[uint]("score_id")),
			scoreColumns.Points.AsName("score_points"),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Order(studentColumns.ID.Ob("asc").Ob(scoreColumns.ID.Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}

func selectFunc3(t *testing.T, db *gorm.DB) []*StudentScore {
	student := &Student{}
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))

	studentScore := &StudentScore{}

	//这是使用名称的逻辑
	var results []*StudentScore
	require.NoError(t, db.Table(student.TableName()).
		Select(gormcnmstub.Merge(
			studentColumns.ID.AsName(gormcnm.Cnm(studentScore.StudentID, "student_id")),
			studentColumns.Name.AsName(gormcnm.Cnm(studentScore.StudentName, "student_name")),
			scoreColumns.ID.AsName(gormcnm.Cnm(studentScore.ScoreID, "score_id")),
			scoreColumns.Points.AsName(gormcnm.Cnm(studentScore.ScorePoints, "score_points")),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Order(studentColumns.ID.Ob("asc").Ob(scoreColumns.ID.Ob("asc")).Ox()).
		Scan(&results).Error)
	t.Log(neatjsons.S(results))
	return results
}
