// Package example4 demonstrates decoration pattern and dynamic column generation with gormcnm
// Auto shows Student and Score models with TableColumns() methods using decoration pattern
// Supports dynamic column name prefixing and flexible column name transformations
//
// example4 包演示使用 gormcnm 的装饰模式和动态列生成
// 自动展示 Student 和 Score 模型，通过 TableColumns() 方法使用装饰模式
// 支持动态列名前缀和灵活的列名转换
package example4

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

func (T *Student) Columns() *StudentColumns {
	return T.TableColumns(gormcnm.NewPlainDecoration())
}

func (T *Student) TableColumns(decoration gormcnm.ColumnNameDecoration) *StudentColumns {
	return &StudentColumns{
		ID:   gormcnm.Cmn(T.ID, "id", decoration),
		Name: gormcnm.Cmn(T.Name, "name", decoration),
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

func (T *Score) Columns() *ScoreColumns {
	return T.TableColumns(gormcnm.NewPlainDecoration())
}

func (T *Score) TableColumns(decoration gormcnm.ColumnNameDecoration) *ScoreColumns {
	return &ScoreColumns{
		ID:        gormcnm.Cmn(T.ID, "id", decoration),
		StudentID: gormcnm.Cmn(T.StudentID, "student_id", decoration),
		Points:    gormcnm.Cmn(T.Points, "points", decoration),
	}
}

type ScoreColumns struct {
	gormcnm.ColumnOperationClass //继承操作函数，让查询更便捷
	// 模型各个列名和类型:
	ID        gormcnm.ColumnName[uint]
	StudentID gormcnm.ColumnName[uint]
	Points    gormcnm.ColumnName[float64]
}
