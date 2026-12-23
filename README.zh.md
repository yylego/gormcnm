<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/gormcnm/release.yml?branch=main&label=BUILD)](https://github.com/yylego/gormcnm/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/gormcnm)](https://pkg.go.dev/github.com/yylego/gormcnm)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/gormcnm/main.svg)](https://coveralls.io/github/yylego/gormcnm?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.27%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/gormcnm.svg)](https://github.com/yylego/gormcnm/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/gormcnm)](https://goreportcard.com/report/github.com/yylego/gormcnm)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# GORMCNM

**gormcnm** - 使用类型安全的列名和编译时验证消除 GORM 操作中的硬编码字符串。

---

## 生态系统

![GORM Type-Safe Ecosystem](assets/gormcnm-ecosystem.svg)

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

---

## 语言生态系统对比

| 语言       | ORM          | 类型安全列         | 示例                                    |
| ---------- | ------------ | ------------------ | --------------------------------------- |
| **Java**   | MyBatis Plus | `Example::getName` | `wrapper.eq(Example::getName, "alice")` |
| **Python** | SQLAlchemy   | `Example.name`     | `query.filter(Example.name == "alice")` |
| **Go**     | **GORMCNM**  | `cls.Name.Eq()`    | `db.Where(cls.Name.Eq("alice"))`        |

---

## 主要特性

- 🎯 **核心价值**：使用类型安全操作避免硬编码列名
- 🎯 **类型安全列操作**：泛型 `ColumnName[T]` 类型，编译时验证
- ⚡ **轻量实现**：类型在编译时检查，运行时这些方法只拼字符串
- 🔄 **重命名安全查询**：IDE 自动补全和自动重命名支持
- 🌍 **丰富查询操作**：全面的比较、范围、模式和聚合操作
- 📋 **生态系统基础**：支持代码生成和仓储模式工具

---

## 安装

```bash
go get github.com/yylego/gormcnm
```

---

## 🔥 快速开始示例

```go
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/done"
	"github.com/yylego/gormcnm"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Account struct {
	Username string `gorm:"primary_key;type:varchar(100);"`
	Nickname string `gorm:"column:nickname;"`
	Age      int    `gorm:"column:age;"`
}

const (
	columnUsername = gormcnm.ColumnName[string]("username")
	columnNickname = gormcnm.ColumnName[string]("nickname")
	columnAge      = gormcnm.ColumnName[int]("age")
)

func main() {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	//CREATE TABLE `accounts` (`username` varchar(100),`nickname` text,`age` integer,PRIMARY KEY (`username`))
	done.Done(db.AutoMigrate(&Account{}))
	//INSERT INTO `accounts` (`username`,`nickname`,`age`) VALUES ("alice","Alice",17)
	done.Done(db.Create(&Account{
		Username: "alice",
		Nickname: "Alice",
		Age:      17,
	}).Error)

	//SELECT * FROM `accounts` WHERE username="alice" ORDER BY `accounts`.`username` LIMIT 1
	var account Account
	done.Done(db.Where(columnUsername.Eq("alice")).First(&account).Error)
	fmt.Println(neatjsons.S(account))

	//UPDATE `accounts` SET `nickname`="Alice-2" WHERE `username` = "alice"
	done.Done(db.Model(&account).Update(columnNickname.Kv("Alice-2")).Error)
	//The account holds its primary key now, so GORM adds it as a second condition
	//SELECT * FROM `accounts` WHERE username="alice" AND `accounts`.`username` = "alice" ORDER BY `accounts`.`username` LIMIT 1
	done.Done(db.Where(columnUsername.Eq("alice")).First(&account).Error)
	fmt.Println(neatjsons.S(account))

	//UPDATE `accounts` SET `age`=18,`nickname`="Alice-3" WHERE `username` = "alice"
	done.Done(db.Model(&account).Updates(columnNickname.Kw("Alice-3").Kw(columnAge.Kv(18)).AsMap()).Error)
	//SELECT * FROM `accounts` WHERE username="alice" AND `accounts`.`username` = "alice" ORDER BY `accounts`.`username` LIMIT 1
	done.Done(db.Where(columnUsername.Eq("alice")).First(&account).Error)
	fmt.Println(neatjsons.S(account))

	//UPDATE `accounts` SET `age`=age + 1 WHERE `username` = "alice"
	done.Done(db.Model(&account).Update(columnAge.KeAdd(1)).Error)
	//SELECT * FROM `accounts` WHERE username="alice" AND `accounts`.`username` = "alice" ORDER BY `accounts`.`username` LIMIT 1
	done.Done(db.Where(columnUsername.Eq("alice")).First(&account).Error)
	fmt.Println(neatjsons.S(account))
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

---

## 🔥 高级查询示例

```go
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/done"
	"github.com/yylego/gormcnm"
	"github.com/yylego/must"
	"github.com/yylego/rese"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Example defines a GORM table with 3 fields (name, type, rank)
type Example struct {
	Name string `gorm:"primary_key;type:varchar(100);"`
	Type string `gorm:"column:type;"`
	Rank int    `gorm:"column:rank;"`
}

// Now define the fields enum vars(name, type rank)
const (
	columnName = gormcnm.ColumnName[string]("name")
	columnType = gormcnm.ColumnName[string]("type")
	columnRank = gormcnm.ColumnName[int]("rank")
)

func main() {
	//new db connection
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	//create example data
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

	{
		//SELECT * FROM `examples` WHERE name="abc" ORDER BY `examples`.`name` LIMIT 1
		var res Example
		must.Done(db.Where("name=?", "abc").First(&res).Error)
		fmt.Println(res)
	}
	{
		//SELECT * FROM `examples` WHERE name="abc" AND type="xyz" AND rank>100 AND rank<200 ORDER BY `examples`.`name` LIMIT 1
		var res Example
		must.Done(db.Where(columnName.Eq("abc")).
			Where(columnType.Eq("xyz")).
			Where(columnRank.Gt(100)).
			Where(columnRank.Lt(200)).
			First(&res).Error)
		fmt.Println(res)
	}
}
```

⬆️ **源码:** [源码](internal/demos/demo2x/main.go)

---

## 🔥 用 gormcngen 生成列名

实际项目里列名靠生成而不是手写：[gormcngen](https://github.com/yylego/gormcngen) 读取每个模型，生成列结构体和 `Columns()` 方法：

```go
func (c *Example) Columns() *ExampleColumns {
    return &ExampleColumns{
        Name: gormcnm.Cnm(c.Name, "name"),
        Type: gormcnm.Cnm(c.Type, "type"),
        Rank: gormcnm.Cnm(c.Rank, "rank"),
    }
}

type ExampleColumns struct {
    gormcnm.ColumnOperationClass // Embedded aids, e.g. cls.Qx(...) and cls.Kw(...)
    Name gormcnm.ColumnName[string]
    Type gormcnm.ColumnName[string]
    Rank gormcnm.ColumnName[int]
}
```

`gormcnm.Cnm(c.Rank, "rank")` 从模型字段推断列的类型，字段类型一改，重新生成之前就会编译报错。定义好列后，通过 `cls` 写查询：

```go
var res Example
cls := res.Columns()
err := db.Where(cls.Name.Eq("abc")).Where(cls.Rank.Gt(100)).Order(cls.Rank.Desc()).First(&res).Error
```

IDE 重构可以统一更新 `cls.X` 列字段的引用；查找 `cls.Name` 的引用，就能找到读写这一列的查询和更新。模型字段与列字段是不同的 Go 符号，模型字段改名后仍需重新生成代码。

👉 查看 **[gormcngen](https://github.com/yylego/gormcngen)** 了解如何配置生成。

---

## 核心 API

`ColumnName[T]` 泛型类型提供类型安全的 SQL 操作：

```go
type ColumnName[T any] string
```

泛型在编译时检查条件参数的类型。列名和 SQL 表达式仍须符合数据库方言。需要加引号时，表名和列名分别处理。

### 比较操作

```go
db.Where(columnAge.Eq(25))       // =
db.Where(columnAge.Ne(25))       // !=
db.Where(columnAge.Gt(18))       // >
db.Where(columnAge.Gte(18))      // >=
db.Where(columnAge.Lt(65))       // <
db.Where(columnAge.Lte(65))      // <=
```

### 范围和模式操作

| 方法                 | SQL                                 | 示例                               |
| -------------------- | ----------------------------------- | ---------------------------------- |
| `Between(a, b)`      | `BETWEEN a AND b`                   | `cls.Age.Between(18, 65)`          |
| `In(values)`         | `IN (...)`                          | `cls.ID.In([]int{1,2,3})`          |
| `Like(pattern)`      | `LIKE pattern`                      | `cls.Name.Like("A%")`              |
| `LikeFold(pattern)`  | `LOWER(column) LIKE LOWER(pattern)` | `cls.Name.LikeFold("%alice%")`     |
| `EqFold(value)`      | `LOWER(column) = LOWER(value)`      | `cls.Domain.EqFold("Example.com")` |
| `Contains(text)`     | `LIKE '%text%'`，`%` `_` 已转义     | `cls.Name.Contains(keyword)`       |
| `ContainsFold(text)` | 忽略大小写的 `Contains`             | `cls.Name.ContainsFold(keyword)`   |
| `IsNull()`           | `IS NULL`                           | `cls.DeletedAt.IsNull()`           |
| `IsNotNull()`        | `IS NOT NULL`                       | `cls.Nickname.IsNotNull()`         |

> 指针类型（`*T`）的列传 `Eq(nil)` / `Ne(nil)` 在 SQL 里匹配不到任何行；判断 NULL 请用 `IsNull()` / `IsNotNull()`。
> GORM 会将 `NotIn` 的空切片展开为 `NOT IN (NULL)`，匹配不到记录。若空列表表示没有排除项，请省略该条件。
> `EqFold` / `LikeFold` / `ContainsFold` 会给列套上 `LOWER()`，列上的普通索引用不到它们。`EqFold` 能走建在 `LOWER(column)` 上的表达式索引；大小写本身没有意义的值，写入时统一成小写、查询用 `Eq` 更快。

### 更新操作

| 方法        | 说明         | 示例                                                    |
| ----------- | ------------ | ------------------------------------------------------- |
| `Kv(value)` | 单字段更新   | `db.Model(&student).Update(cls.Age.Kv(26))`             |
| `Kw(value)` | 构建更新映射 | `cls.Age.Kw(26).Kw(cls.Nickname.Kv("NewNick")).AsMap()` |
| `KeAdd(n)`  | 表达式：加   | `db.Model(&student).Update(cls.Age.KeAdd(1))`           |
| `KeSub(n)`  | 表达式：减   | `db.Model(&student).Update(cls.Score.KeSub(10))`        |

`NameAddExcluded()` 用于 upsert 累加：把 `cls.Kw(cls.Wins.NameAddExcluded()).AsMap()` 经 `clause.Assignments` 放进 `clause.OnConflict`，插入撞上已有的行时，把带来的值加上去。PostgreSQL 和 SQLite 支持。

### ColumnValueMap 用法

`ColumnValueMap` 用于多列更新，配合 `gormrepo.Updates`、`gormrepo.UpdatesM` 或 GORM 原生 `db.Updates` 使用。

**使用 gormrepo.Updates**（需要 `AsMap()` 转换）：

```go
repo.Updates(where, func(cls *AccountColumns) map[string]any {
    return cls.
        Kw(cls.Nickname.Kv(newNickname)).
        Kw(cls.Password.Kv(newPassword)).
        AsMap() // 转换为 map[string]any 类型
})
```

**使用 gormrepo.UpdatesM**（无需 `AsMap()`，推荐）：

```go
repo.UpdatesM(where, func(cls *AccountColumns) gormcnm.ColumnValueMap {
    return cls.
        Kw(cls.Nickname.Kv(newNickname)).
        Kw(cls.Password.Kv(newPassword))
    // 不需要 AsMap()！
})
```

**使用 GORM 原生 db.Updates**：

```go
db.Model(&account).Updates(
    cls.Nickname.Kw(newNickname).
        Kw(cls.Password.Kv(newPassword)).
        AsMap(),
)
```

### 聚合与排序

| 方法               | SQL                        | 示例                               |
| ------------------ | -------------------------- | ---------------------------------- |
| `Count()`          | `COUNT(column)`            | `db.Select(cls.ID.Count())`        |
| `CountAs(alias)`   | `COUNT(column) AS alias`   | `db.Select(cls.ID.CountAs("cnt"))` |
| `Asc()` / `Desc()` | `ORDER BY column ASC/DESC` | `db.Order(cls.Age.Desc())`         |
| `Ob(direction)`    | `ORDER BY`                 | `db.Order(cls.Age.Ob("asc").Ox())` |

`Sum`、`Avg`、`Max`、`Min`、`CountDistinct` 同样分两种：只查一个值用不带别名的，扫描到结构体字段用 `As` 结尾的。

### 选列别名

| 方法                              | SQL               | 示例                                          |
| --------------------------------- | ----------------- | --------------------------------------------- |
| `AsAlias(alias)` / `As(alias)`    | `column AS alias` | `db.Select(cls.Name.AsAlias("student_name"))` |
| `AsName(alias)` / `NameAs(alias)` | `column AS alias` | `db.Select(cls.Name.NameAs(res.StudentName))` |

`AsAlias` 和 `As` 完全一样，哪个读着顺用哪个：`As` 读起来就跟 SQL 一样。两者的别名都是字符串。

`AsName` 和 `NameAs` 完全一样，哪个读着顺用哪个：`NameAs` 按 SQL 的顺序读。两者的别名都是同类型的列。示例里的 `res` 是结果结构体生成的列，写错名字或类型对不上，编译就报错。

---

## 🔗 配合 gormrepo 使用

将 **gormcnm** 与 **[gormrepo](https://github.com/yylego/gormrepo)** 配合使用，获得类型安全的 CRUD 操作。

### 快速预览

```go
// 创建 repo，传入列定义
repo := gormrepo.NewRepo(&Account{}, (&Account{}).Columns())

// 也可以用 gormrepo/gormclass 简洁写法
// repo := gormrepo.NewRepo(gormclass.Use(&Account{}))

// 类型安全查询
account, err := repo.With(ctx, db).First(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})

// 条件查询
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).Where(cls.Age.Lte(65))
})

// 类型安全更新
err = repo.With(ctx, db).Updates(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Username.Eq("alice"))
    },
    func(cls *AccountColumns) map[string]any {
        return cls.Kw(cls.Age.Kv(26)).Kw(cls.Nickname.Kv("NewNick")).AsMap()
    },
)
```

👉 查看 **[gormrepo](https://github.com/yylego/gormrepo)** 获取完整文档和更多示例。

---

## 扩展包

gormcnm 提供用于特定数据库操作的扩展子包：

- 📦 **gormcnmjson** - 类型安全的 JSON 列操作（支持 SQLite JSON 函数）。数值和布尔转换同样适用于命名类型；JSON 路径中的单引号会转义。列名仍须来自可信的 SQL 表达式。

对象路径可写成 `specs.brand`，根数组的第一个元素可写成 `[0]`。`Set` 将布尔值写成 JSON 的 `true` 或 `false`。

```go
meta := gormcnmjson.Raw(cls.Meta)
db.Where(meta.Get[string]("brand").Eq("Apple"))                     // meta ->> '$.brand'
db.Where(meta.Get[float64]("score").Gte(4.5))                       // CAST(meta ->> '$.score' AS REAL)
db.Model(&product).Update(cls.Meta.Name(), meta.Set("price", 1099)) // JSON_SET with bound params
```

**未来扩展**（计划中）：

| 包名        | 用途         | 状态   |
| ----------- | ------------ | ------ |
| gormcnmtext | 文本搜索操作 | 计划中 |
| gormcnmdate | 日期时间操作 | 计划中 |
| gormcnmmath | 数学运算操作 | 计划中 |

---

## 关联项目

探索完整的 GORM 生态系统集成包：

### 核心生态

- **[gormcnm](https://github.com/yylego/gormcnm)** - GORM 基础层，提供类型安全的列操作和语句构造（当前项目）
- **[gormcngen](https://github.com/yylego/gormcngen)** - 使用 AST 的代码生成工具，支持类型安全的 GORM 操作
- **[gormrepo](https://github.com/yylego/gormrepo)** - Repo 模式实现，遵循 GORM 最佳实践
- **[gormmom](https://github.com/yylego/gormmom)** - 原生语言 GORM 标签生成引擎，支持智能列名
- **[gormzhcn](https://github.com/yylego/gormzhcn)** - 完整的 GORM 中文编程接口

每个包针对 GORM 开发的不同方面，从本地化到类型安全和代码生成。

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
