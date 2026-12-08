package cgorm

import (
	"context"
	"fmt"
	clogger "go-iam/server/internal/custom/c_logger"

	"gorm.io/gorm"
)

var _db gorm.DB

func SetDB(db *gorm.DB) {
	clogger.DebugZap(fmt.Sprintf("设置全局db成功, 数据库信息: %v", db.Migrator().CurrentDatabase()))
	_db = *db
}

func GetDB(ctx context.Context) *gorm.DB {
	return _db.WithContext(ctx)
}
