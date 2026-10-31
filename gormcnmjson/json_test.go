package gormcnmjson_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcnm"
	"github.com/yylego/gormcnm/gormcnmjson"
	"github.com/yylego/gormcnm/internal/tests"
	"github.com/yylego/must"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Product struct {
	Code string         `gorm:"primarykey"`
	Name string         `gorm:"type:varchar(100)"`
	Meta datatypes.JSON `gorm:"type:json"`
}

const (
	columnCode = gormcnm.ColumnName[string]("code")
	columnName = gormcnm.ColumnName[string]("name")
	columnMeta = gormcnm.ColumnName[datatypes.JSON]("meta")
)

func TestColumn_Get(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"brand":"Apple","price":999}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"brand":"HuaWei","price":899}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"brand":"XiaoMi","price":799}`))},
		}
		must.Done(db.Create(&products).Error)

		var results []Product
		require.NoError(t, db.Where(gormcnmjson.Raw(columnMeta).Get[string]("brand").Eq("Apple")).Find(&results).Error)

		require.Len(t, results, 1)
		require.Equal(t, "iPhone", results[0].Name)
	})
}

func TestColumn_Get_Int(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"brand":"Apple","price":999}`))},
			{Code: "P002", Name: "MacBook", Meta: datatypes.JSON([]byte(`{"brand":"Apple","price":1999}`))},
			{Code: "P003", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"brand":"HuaWei","price":699}`))},
			{Code: "P004", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"brand":"XiaoMi","price":899}`))},
		}
		must.Done(db.Create(&products).Error)

		var results []Product
		require.NoError(t, db.Where(gormcnmjson.Raw(columnMeta).Get[int]("price").Gt(1000)).Find(&results).Error)

		require.Len(t, results, 1)
		require.Equal(t, "MacBook", results[0].Name)
	})
}

func TestColumn_Get_FloatAndBool(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"score":4.8,"hot":true}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"score":4.5,"hot":false}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"score":4.9,"hot":true}`))},
		}
		must.Done(db.Create(&products).Error)

		meta := gormcnmjson.Raw(columnMeta)
		var names []string
		require.NoError(t, db.Model(&Product{}).Where(meta.Get[float64]("score").Gte(4.8)).Order(columnCode.Name()).Pluck(string(columnName), &names).Error)
		require.Equal(t, []string{"iPhone", "Mi14"}, names)

		names = nil
		require.NoError(t, db.Model(&Product{}).Where(meta.Get[bool]("hot").Eq(false)).Pluck(string(columnName), &names).Error)
		require.Equal(t, []string{"Mate60"}, names)
	})
}

func TestColumn_Length(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"tags":["phone","5G","iOS"]}`))},
			{Code: "P002", Name: "MacBook", Meta: datatypes.JSON([]byte(`{"tags":["laptop","macOS"]}`))},
			{Code: "P003", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"tags":["phone","5G"]}`))},
			{Code: "P004", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"tags":["phone"]}`))},
		}
		must.Done(db.Create(&products).Error)

		var results []Product
		require.NoError(t, db.Where(gormcnmjson.Raw(columnMeta).Length("tags").Gt(2)).Find(&results).Error)

		require.Len(t, results, 1)
		require.Equal(t, "iPhone", results[0].Name)
	})
}

func TestColumn_Extract(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"specs":{"storage":"128GB","chip":"A17"}}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"specs":{"storage":"256GB","chip":"Kirin"}}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"specs":{"storage":"512GB","chip":"Snapdragon"}}`))},
		}
		must.Done(db.Create(&products).Error)

		var result struct {
			Name    string
			Storage string
		}
		require.NoError(t, db.Table("products").
			Select(columnName.Name()+", "+gormcnmjson.Raw(columnMeta).Extract("specs.storage").As("storage")).
			Where(columnName.Eq("iPhone")).
			First(&result).Error)

		require.Equal(t, "iPhone", result.Name)
		require.JSONEq(t, `"128GB"`, result.Storage) // Extract keeps the JSON encoding // Extract 保留 JSON 编码
	})
}

func TestColumn_As(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"specs":{"chip":"A17"}}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"specs":{"chip":"Kirin"}}`))},
		}
		must.Done(db.Create(&products).Error)

		chip := gormcnmjson.Raw(columnMeta).Extract("specs.chip")
		require.Equal(t, chip.AsAlias("chip"), chip.As("chip"))

		var result struct {
			Name string
			Chip string
		}
		require.NoError(t, db.Table("products").
			Select(columnName.Name()+", "+chip.As("chip")).
			Where(columnName.Eq("Mate60")).
			First(&result).Error)

		require.Equal(t, "Mate60", result.Name)
		require.JSONEq(t, `"Kirin"`, result.Chip) // Extract keeps the JSON encoding // Extract 保留 JSON 编码

	})
}

func TestColumn_Type(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"brand":"value"}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"brand":"value"}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"brand":"value"}`))},
		}
		must.Done(db.Create(&products).Error)

		meta := gormcnmjson.Raw(columnMeta)

		var result struct {
			RootType string
			PathType string
		}
		require.NoError(t, db.Table("products").
			Select(meta.Type("").As("root_type")+", "+meta.Type("brand").As("path_type")).
			Limit(1).
			Scan(&result).Error)

		require.Equal(t, "object", result.RootType)
		require.Equal(t, "text", result.PathType)
	})
}

func TestColumn_Valid(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"valid":true}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"valid":true}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"valid":true}`))},
		}
		must.Done(db.Create(&products).Error)

		var result struct {
			IsValid int
		}
		require.NoError(t, db.Table("products").
			Select(gormcnmjson.Raw(columnMeta).Valid().As("is_valid")).
			Limit(1).
			Scan(&result).Error)

		require.Equal(t, 1, result.IsValid)
	})
}

func TestColumn_Remove(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"brand":"Apple","price":999}`))},
		}
		must.Done(db.Create(&products).Error)

		var result struct {
			Rest string
		}
		require.NoError(t, db.Table("products").
			Select(gormcnmjson.Raw(columnMeta).Remove("price").As("rest")).
			Take(&result).Error)

		require.JSONEq(t, `{"brand":"Apple"}`, result.Rest)
	})
}

func TestColumn_Update(t *testing.T) {
	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&Product{}))

		products := []Product{
			{Code: "P001", Name: "iPhone", Meta: datatypes.JSON([]byte(`{"brand":"Apple","price":999}`))},
			{Code: "P002", Name: "Mate60", Meta: datatypes.JSON([]byte(`{"brand":"HuaWei","price":899}`))},
			{Code: "P003", Name: "Mi14", Meta: datatypes.JSON([]byte(`{"brand":"XiaoMi","price":799}`))},
		}
		must.Done(db.Create(&products).Error)

		require.NoError(t, db.Model(&Product{}).
			Where(columnCode.Eq("P001")).
			Update(string(columnMeta), gormcnmjson.Raw(columnMeta).Set("price", 1099)).Error)
		// Quotes in a text value are bound as a param, not spliced into the SQL
		// 文本值里的引号作为参数绑定，不会拼进 SQL
		require.NoError(t, db.Model(&Product{}).
			Where(columnCode.Eq("P001")).
			Update(string(columnMeta), gormcnmjson.Raw(columnMeta).Set("brand", `O'Brien "Apple"`)).Error)

		var updated Product
		require.NoError(t, db.Where(columnCode.Eq("P001")).First(&updated).Error)

		var meta map[string]any
		require.NoError(t, json.Unmarshal(updated.Meta, &meta))
		require.Equal(t, float64(1099), meta["price"])
		require.Equal(t, `O'Brien "Apple"`, meta["brand"])

		var others []Product
		require.NoError(t, db.Where(columnCode.Ne("P001")).Order(columnCode.Name()).Find(&others).Error)
		require.Len(t, others, 2)
		require.JSONEq(t, `{"brand":"HuaWei","price":899}`, string(others[0].Meta))
	})
}

func TestColumn_New(t *testing.T) {
	type ProductWithString struct {
		Code string `gorm:"primarykey"`
		Name string `gorm:"type:varchar(100)"`
		Meta string `gorm:"type:json"`
	}

	const stringMeta = gormcnm.ColumnName[string]("meta")

	tests.NewDBRun(t, func(db *gorm.DB) {
		must.Done(db.AutoMigrate(&ProductWithString{}))

		products := []ProductWithString{
			{Code: "P001", Name: "iPhone", Meta: `{"brand":"Apple","price":999}`},
			{Code: "P002", Name: "Mate60", Meta: `{"brand":"HuaWei","price":899}`},
			{Code: "P003", Name: "Mi14", Meta: `{"brand":"XiaoMi","price":799}`},
		}
		must.Done(db.Create(&products).Error)

		var results []ProductWithString
		require.NoError(t, db.Where(gormcnmjson.New(stringMeta).Get[string]("brand").Eq("Apple")).Find(&results).Error)

		require.Len(t, results, 1)
		require.Equal(t, "iPhone", results[0].Name)
	})
}
