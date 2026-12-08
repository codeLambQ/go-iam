package initialize

import (
	"context"
	"fmt"
	"go-iam/server/internal/configs"
	clogger "go-iam/server/internal/custom/c_logger"
	"go-iam/server/internal/static"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func StartServer() error {
	fmt.Println("开始进行程序初始化")
	// 导入 zap
	// 日志配置
	encoderConfig := zap.NewProductionEncoderConfig()
	// 设置日期格式
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
	// 设置调用路径
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	// 设置日志等级为大写，并带有颜色
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
	fileEncoder := consoleEncoder.Clone()

	levelStr := configs.GetConfig().Logger.Level
	level := initLevel(levelStr)

	// 获取日志文件的绝对路径
	tmpPath := configs.GetConfig().Logger.Path
	if !path.IsAbs(tmpPath) {
		var err error
		tmpPath, err = filepath.Abs(tmpPath)
		if err != nil {
			return err
		}
	}
	fileName := path.Join(tmpPath, configs.GetConfig().Logger.Filename)

	core := zapcore.NewTee(
		zapcore.NewCore(fileEncoder, zapcore.AddSync(&lumberjack.Logger{
			Filename:   fileName,
			MaxSize:    10,
			MaxAge:     7,
			MaxBackups: 10,
			LocalTime:  true,
			Compress:   true,
		}), level),
		zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level),
	)
	logger := zap.New(core, zap.AddCaller())
	logger.Info("日志记录开始.....")
	ctx := context.WithValue(context.Background(), static.CtxTraceID, "init-logger")
	clogger.SetLogger(logger)
	selLog := clogger.GetLogger(ctx)

	selLog.InfoZap("全局 logger")
	// 导入 grom
	// 导入 gin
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
