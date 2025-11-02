package main

import (
	"fmt"
	//"log"
	//"os"
	"time"

	//"github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Book struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"type:varchar(100);not null"`
	Price       int64
	PublishDate *time.Time

	//一对多
	PublishID int
	Publish   Publish
	//多对多
	Authors []Author `gorm:"many2many:book_authors;"`
}
type Publish struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"type:varchar(100);not null"`
	Addr string `gorm:"type:varchar(100)"`
}
type Author struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"type:varchar(100);not null"`
	Age  int
}

func main() {
	// 连接数据库
	dsn := "root:Hdu1080933@tcp(10.192.0.57)/mydatabase?charset=utf8mb4&parseTime=True&loc=Local"
	// // 创建日志对象
	// newLogger := logger.New(
	// 	log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
	// 	logger.Config{
	// 		//SlowThreshold: time.Second,   // 慢 SQL 阈值
	// 		LogLevel: logger.Info, // 日志级别
	// 	},
	// )
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接数据库失败", err)
		return
	}
	fmt.Println("连接数据库成功", db)
	//创建关联模型
	db.AutoMigrate(&Book{}, &Publish{}, &Author{})
	db.Create(&Author{Name: "zzzh", Age: 222})
}
