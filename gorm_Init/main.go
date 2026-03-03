package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type UserModel struct {
	ID              int              `gorm:"primaryKey"`
	Name            string           `gorm:"not null;unique"`
	Age             int              `gorm:"default:18"`
	UserDetailModel *UserDetailModel `gorm:"foreignKey:UserID"`
	CreatedAt       time.Time
}

type AgeCount struct {
	Age   int
	Count int
}

type UserDetailModel struct {
	ID        int
	UserID    int        `gorm:"unique"`
	UserModel *UserModel `gorm:"foreignKey:UserID"`
	Email     string     `gorm:"not null;unique"`
}

type ReaderModel struct {
	ID          int
	Name        string
	ArticleList []ArticleModel `gorm:"many2many:reader2_article_models;joinForeignKey:ReaderID;joinReferences:ArticleID"`
}

type ArticleModel struct {
	ID    int
	Title string
}

type Reader2ArticleModel struct {
	ReaderID     int           `gorm:"primaryKey"`
	ReaderModel  *ReaderModel  `gorm:"foreignKey:ReaderID"`
	ArticleID    int           `gorm:"primaryKey"`
	ArticleModel *ArticleModel `gorm:"foreignKey:ArticleID"`
	Title        string        `gorm:"size:32"json:"title"`
	CreatedAt    time.Time     `json:"created_at"`
}

func main() {
	dsn := "root:4008208820@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		log.Fatalln("数据库连接失败: ", err)
	}

	db.AutoMigrate(&UserModel{}, &UserDetailModel{}, &ReaderModel{}, &ArticleModel{}, &Reader2ArticleModel{})
	var userList []UserModel
	var user UserModel
	var nameList []string
	db.Where("id > ?", 1).Order("id desc").Order("age asc").Find(&userList)
	db.Where("id = ?", 1).Find(&user)
	db.Model(UserModel{}).Select("name").Scan(&nameList)
	var ageCountList []AgeCount
	db.Model(UserModel{}).Group("age").Select("age", "count(*) as count").Scan(&ageCountList)
	// db.Model(UserModel{}).Pluck("name", &nameList)
	fmt.Println(userList)
	fmt.Println(nameList)
	fmt.Println(ageCountList)
	
	fmt.Println(user)
	// db.First(&userList)

	// db.Create(&UserModel{
	// 	Name: "张三",
	// 	Age:  18,
	// })

	// db.Find(&userList, "name = ?", "张三")

	// db.Take(&user, 1)

	// db.Model(&user).Update("name", "张四")

	// db.Delete(&UserModel{}, 1)

	// db.Create(&UserModel{
	// 	Name: "王五",
	// 	Age:  22,
	// 	UserDetailModel: &UserDetailModel{
	// 		Email: "555@qq.com",
	// 	},
	// })
	db.Preload("UserDetailModel").Take(&user, 7) // 反查
	fmt.Println(user.UserDetailModel.Email)

	// 关联查询
	// 再多对多关系自定义新表时要使用SetupJoinTable
	db.SetupJoinTable(&ReaderModel{}, "ArticleList", &Reader2ArticleModel{})
	err = db.Create(&ReaderModel{
		Name: "李四",
		ArticleList: []ArticleModel{
			{
				Title: "Go语言基础",
			},
			{
				Title: "Gin基础",
			},
		},
	}).Error

	if err != nil {
		var readerModel ReaderModel
		db.Preload("ArticleList").Take(&readerModel, 1)
	}
}
