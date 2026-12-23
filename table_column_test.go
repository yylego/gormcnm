package gormcnm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTableColumn_NameAs(t *testing.T) {
	const columnName = ColumnName[string]("name")
	const studentName = ColumnName[string]("student_name")

	tableColumn := columnName.TN("students")
	require.Equal(t, "students.name as student_name", tableColumn.NameAs(studentName))
	require.Equal(t, tableColumn.AsName(studentName), tableColumn.NameAs(studentName))
}

func TestTableColumn_As(t *testing.T) {
	const columnName = ColumnName[string]("name")

	tableColumn := columnName.TN("students")
	require.Equal(t, "students.name as student_name", tableColumn.As("student_name"))
	require.Equal(t, tableColumn.AsAlias("student_name"), tableColumn.As("student_name"))
}

func TestTableColumn_Eq(t *testing.T) {
	const columnID = ColumnName[int]("id")
	const columnStudentID = ColumnName[int]("student_id")

	studentID := columnID.TN("students")
	scoreStudentID := columnStudentID.TN("scores")

	require.Equal(t, "students.id = scores.student_id", studentID.Eq(scoreStudentID))
	require.Equal(t, "students.id != scores.student_id", studentID.Ne(scoreStudentID))
	require.Equal(t, "students.id >= scores.student_id", studentID.Op(">=", scoreStudentID))
}

func TestTableColumn_Ob(t *testing.T) {
	const columnRank = ColumnName[int]("rank")

	tableColumn := columnRank.TN("students")
	require.Equal(t, Ordering("students.rank desc"), tableColumn.Ob("desc"))
	require.Equal(t, ColumnName[int]("students.rank"), tableColumn.Cnm())
	require.Equal(t, tableColumn.ColumnName(), tableColumn.Cnm())
}

func TestColumnName_TB(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "students.name", columnName.TB(plainTableName("students")).Name())
	require.Equal(t, "students.name", columnName.TC(plainTableName("students")).Name())
}

func TestColumnName_WithTableName(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "students.name", columnName.WithTableName("students").Name())
	require.Equal(t, columnName.TN("students").Name(), columnName.WithTableName("students").Name())
}
