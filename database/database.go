package database

import (
	"hair/models"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Init 初始化数据库连接并自动迁移
func Init() {
	var err error
	DB, err = gorm.Open(sqlite.Open("hair.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 自动迁移表结构
	err = DB.AutoMigrate(
		&models.Member{},
		&models.Transaction{},
		&models.SystemSetting{},
		&models.SystemLog{},
	)
	if err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	// 初始化默认设置
	var count int64
	DB.Model(&models.SystemSetting{}).Count(&count)
	if count == 0 {
		DB.Create(&models.SystemSetting{
			Phone:            "",
			Email:            "862422385@qq.com",
			DefaultDeduction: 30.0,
		})
	}

	log.Println("数据库初始化成功")
}
