---
title: GORM 与数据持久化
summary: 使用 GORM 连接数据库、定义模型并完成自动迁移与常用增删改查操作。
quiz:
  - question: "在 GORM 中让结构体字段作为主键，通常使用哪个标签？"
    options:
      - "gorm:\"primaryKey\""
      - "json:\"id\""
      - "binding:\"required\""
    answer: 0
    explanation: "`gorm:\"primaryKey\"` 声明主键字段；`json` 标签只影响序列化。"
  - question: "GORM 中自动创建或更新表结构的方法叫什么？"
    options:
      - "AutoMigrate"
      - "CreateTable"
      - "SyncSchema"
    answer: 0
    explanation: "`db.AutoMigrate(&Model{})` 会根据结构体自动建表或补充缺失的列与索引。"
---

实际项目中的 API 几乎都要读写数据库。GORM 是 Go 生态最常用的 ORM 框架，对新手友好，也提供足够灵活的 SQL 能力。

## 连接数据库

```go
import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openDB(path string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(path), &gorm.Config{})
}
```

连接 MySQL 时只需替换驱动：

```go
dsn := "user:password@tcp(127.0.0.1:3306)/baldsquad?charset=utf8mb4&parseTime=True&loc=Local"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
```

## 定义模型

```go
type Course struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Slug      string    `gorm:"uniqueIndex;size:120;not null" json:"slug"`
	Summary   string    `gorm:"size:500" json:"summary"`
	Status    string    `gorm:"size:16;default:published" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

## 自动迁移

```go
if err := db.AutoMigrate(&Course{}, &Chapter{}, &Quiz{}); err != nil {
	log.Fatalf("migrate failed: %v", err)
}
```

## 常用 CRUD

```go
// 创建
course := Course{Title: "Gin 实战", Slug: "gin", Status: "published"}
if err := db.Create(&course).Error; err != nil {
	return err
}

// 查询单条
var found Course
err := db.Where("slug = ?", "gin").First(&found).Error

// 列表 + 分页
var items []Course
db.Where("status = ?", "published").Order("id desc").Offset(0).Limit(20).Find(&items)

// 更新指定字段
db.Model(&found).Updates(map[string]any{"title": "Gin 实战（第二版）"})

// 删除
db.Delete(&found)
```

## 事务与参数化查询

```go
err := db.Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&chapter).Error; err != nil {
		return err
	}
	return tx.Model(&course).Update("chapter_count", gorm.Expr("chapter_count + 1")).Error
})

// 始终使用占位符，避免 SQL 注入
db.Where("title LIKE ?", "%"+kw+"%").Find(&items)
```

> 小提示：查询时注意区分 `First`（找不到返回 `gorm.ErrRecordNotFound`）与 `Find`（返回空切片、不报错）。
