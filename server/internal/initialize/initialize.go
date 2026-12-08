package initialize

import (
	"fmt"
	"strings"

	"go.uber.org/zap/zapcore"
)

func StartServer() error {
	fmt.Println("开始进行程序初始化")
	if err := initLogger(); err != nil {
		return err
	}
	// 导入 grom
	fmt.Println("开始导入 gorm")
	if err := initDB(); err != nil {
		return err
	}
	// 导入 gin
	if err := initGin(); err != nil {
		return err
	}
	return nil
}

func initLevel(level string) zapcore.LevelEnabler {
	level = strings.ToLower(level)
	switch level {
	case "info":
		return zapcore.InfoLevel
	case "debug":
		return zapcore.DebugLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}
