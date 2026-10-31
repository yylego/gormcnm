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

func TestColumnName_WithTableName(t *testing.T) {
	const columnName = ColumnName[string]("name")

	require.Equal(t, "students.name", columnName.WithTableName("students").Name())
	require.Equal(t, columnName.TN("students").Name(), columnName.WithTableName("students").Name())
}
