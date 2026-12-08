package initialize

import (
	"go-iam/server/internal/configs"
	cgorm "go-iam/server/internal/custom/c_gorm"
	clogger "go-iam/server/internal/custom/c_logger"
	"go-iam/server/internal/static"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func initDB() error {
	database := configs.GetConfig().Database
	dsn, err := database.GetDsh()
	if err != nil {
		return err
	}
	env := configs.GetConfig().Server.Env
	var LogLevel logger.LogLevel
	if env == static.EnvDebug {
		LogLevel = logger.Info
	} else {
		LogLevel = logger.Error
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: clogger.NewGormLogger(logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      LogLevel,
			Colorful:      env == static.EnvDebug,
		}),
	})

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
