// Package example3 demonstrates namespace pattern and manual column definition with gormcnm
// Auto shows Student and Score models with Columns() methods returning column name collections
// Supports avoiding column name conflicts across multiple tables
//
// example3 包演示使用 gormcnm 的命名空间模式和手动列定义
// 自动展示 Student 和 Score 模型，通过 Columns() 方法返回列名集合
// 支持避免多个表之间的列名冲突
package example3

import "github.com/yylego/gormcnm"

// 当模型/表的数量比较多时，也可以使用名字空间把列名包裹起来
// 比如下面的 StudentColumns 和 ScoreColumns 两个名字空间
// 这样就能在不同表有重名的列时就能避免混淆
// 区分得很清楚
// 当然这个代码其实可以通过语法分析自动得到
// 在项目 https://github.com/yylego/gormcngen 里有自动生成列名的逻辑，就能自动配置啦，里面有各种示例，非常便捷

type Student struct {
	ID   uint
	Name string
}

func (*Student) TableName() string {
	return "students"
}

func (*Student) Columns() *StudentColumns {
	return &StudentColumns{
		ID:   "id",
		Name: "name",
	}
}

type StudentColumns struct {
	gormcnm.ColumnOperationClass //继承操作函数，让查询更便捷
	// 模型各个列名和类型:
	ID   gormcnm.ColumnName[uint]
	Name gormcnm.ColumnName[string]
}

type Score struct {
	ID        uint
	StudentID uint
	Points    float64
}

func (*Score) TableName() string {
	return "scores"
}

func (*Score) Columns() *ScoreColumns {
	return &ScoreColumns{
		ID:        "id",
		StudentID: "student_id",
		Points:    "points",
	}
}

type ScoreColumns struct {
	gormcnm.ColumnOperationClass //继承操作函数，让查询更便捷
	// 模型各个列名和类型:
	ID        gormcnm.ColumnName[uint]
	StudentID gormcnm.ColumnName[uint]
	Points    gormcnm.ColumnName[float64]
}
