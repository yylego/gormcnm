// Code generated using sure/cls_stub_gen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/sure

//go:build !sure_generate

// Generated from: stub.gen_test.go:46 -> gormcnmstub.TestGen
// ========== SURE:DO-NOT-EDIT-SECTION:END ==========

package gormcnmstub

import (
	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func OK() bool {
	return stub.OK()
}
func CreateCondition(stmt string, args ...any) *gormcnm.QxConjunction {
	return stub.CreateCondition(stmt, args...)
}
func NewQx(stmt string, args ...any) *gormcnm.QxConjunction {
	return stub.NewQx(stmt, args...)
}
func Qx(stmt string, args ...any) *gormcnm.QxConjunction {
	return stub.Qx(stmt, args...)
}
func CreateSelect(stmt string, args ...any) *gormcnm.SelectStatement {
	return stub.CreateSelect(stmt, args...)
}
func NewSx(stmt string, args ...any) *gormcnm.SelectStatement {
	return stub.NewSx(stmt, args...)
}
func Sx(stmt string, args ...any) *gormcnm.SelectStatement {
	return stub.Sx(stmt, args...)
}
func NewColumnValueMap() gormcnm.ColumnValueMap {
	return stub.NewColumnValueMap()
}
func NewKw() gormcnm.ColumnValueMap {
	return stub.NewKw()
}
func CreateColumnValueMap(columnName string, value any) gormcnm.ColumnValueMap {
	return stub.CreateColumnValueMap(columnName, value)
}
func Kw(columnName string, value any) gormcnm.ColumnValueMap {
	return stub.Kw(columnName, value)
}
func Where(db *gorm.DB, qxs ...*gormcnm.QxConjunction) *gorm.DB {
	return stub.Where(db, qxs...)
}
func OrderByColumns(db *gorm.DB, obs ...gormcnm.Ordering) *gorm.DB {
	return stub.OrderByColumns(db, obs...)
}
func UpdateColumns(db *gorm.DB, kws ...gormcnm.ColumnValueMap) *gorm.DB {
	return stub.UpdateColumns(db, kws...)
}
func CombineColumnNames(a ...gormcnm.ColumnNameInterface) string {
	return stub.CombineColumnNames(a...)
}
func MergeNames(a ...gormcnm.ColumnNameInterface) string {
	return stub.MergeNames(a...)
}
func ColumnNames(columns ...gormcnm.ColumnNameInterface) []string {
	return stub.ColumnNames(columns...)
}
func ClauseColumns(columns ...gormcnm.ColumnNameInterface) []clause.Column {
	return stub.ClauseColumns(columns...)
}
func CombineNameGroups(groups ...[]string) string {
	return stub.CombineNameGroups(groups...)
}
func MergeNameGroups(groups ...[]string) string {
	return stub.MergeNameGroups(groups...)
}
func CombineExpressions(a ...string) string {
	return stub.CombineExpressions(a...)
}
func Merge(a ...string) string {
	return stub.Merge(a...)
}
func Count() string {
	return stub.Count()
}
func CountAs(alias string) string {
	return stub.CountAs(alias)
}
func CountCaseWhen(condition string) string {
	return stub.CountCaseWhen(condition)
}
func CountCaseWhenAs(condition string, alias string) string {
	return stub.CountCaseWhenAs(condition, alias)
}
func CountCaseWhenQxSx(qx *gormcnm.QxConjunction, alias string) *gormcnm.SelectStatement {
	return stub.CountCaseWhenQxSx(qx, alias)
}
func CombineSelectStatements(cs ...*gormcnm.SelectStatement) *gormcnm.SelectStatement {
	return stub.CombineSelectStatements(cs...)
}
func MergeSelects(cs ...*gormcnm.SelectStatement) *gormcnm.SelectStatement {
	return stub.MergeSelects(cs...)
}
func Select(db *gorm.DB, sxs ...*gormcnm.SelectStatement) *gorm.DB {
	return stub.Select(db, sxs...)
}
func LEFTJOIN(tableName string) *gormcnm.TableJoin {
	return stub.LEFTJOIN(tableName)
}
func RIGHTJOIN(tableName string) *gormcnm.TableJoin {
	return stub.RIGHTJOIN(tableName)
}
func INNERJOIN(tableName string) *gormcnm.TableJoin {
	return stub.INNERJOIN(tableName)
}
func CROSSJOIN(tableName string) *gormcnm.TableJoin {
	return stub.CROSSJOIN(tableName)
}
