package initialize

import (
	"go-iam/server/internal/configs"
	cgorm "go-iam/server/internal/custom/c_gorm"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func initDB() error {
	database := configs.GetConfig().Database
	dsn, err := database.GetDsh()
	if err != nil {
		return err
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)
	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 设置全局 db
	cgorm.SetDB(db)

	return nil
}
