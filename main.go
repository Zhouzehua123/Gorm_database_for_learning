package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Book struct {
	ID         uint   `gorm:"primarykey"`
	Title      string `gorm:"type:varchar(100);unique;not null"`
	Price      int64
	Is_publish byte `gorm:"default:1"`
}

func main() {

	dsn := "root:Hdu1080933@tcp(127.0.0.1:3306)/mydatabase?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接数据库失败", err)
		return
	}
	fmt.Println("连接数据库成功", db)
	db.AutoMigrate(&Book{})
	book01 := Book{Title: "西游记", Price: 89}
	ret := db.Create(&book01)
	fmt.Println("ret", ret)
	fmt.Println("ID:", book01.ID)
}
