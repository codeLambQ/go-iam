package clogger

import (
	"context"
	"fmt"
	"go-iam/server/internal/static"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var _log SelfLogger

type SelfLogger struct {
	zapLog *zap.Logger
	ctx    context.Context
}

func SetLogger(logger *zap.Logger) {
	_log.zapLog = logger
	zap.ReplaceGlobals(_log.zapLog)
}

func GetLogger(ctx context.Context) *SelfLogger {
	// 从 ctx 中获取 SelfLogger
	if selfLogger, ok := ctx.Value(static.CtxLoggerKey).(*SelfLogger); ok {
		return selfLogger
	}
	log := &SelfLogger{}
	if traceId, ok := ctx.Value(static.CtxTraceID).(string); ok {
		log.zapLog = _log.zapLog.Named(traceId)
	} else {
		log.zapLog = _log.zapLog.Named("temp-logger")
	}

	log.ctx = context.WithValue(ctx, static.CtxLoggerKey, log)
	return log
}

func (_self *SelfLogger) Debug(msg string, data ...any) {
	_self.zapLog.Debug(fmt.Sprintf(msg, data...))
}

func (_self *SelfLogger) DebugZap(msg string, fields ...zap.Field) {
	_self.zapLog.Log(zapcore.DebugLevel, msg, fields...)
}

func (_self *SelfLogger) Info(msg string, data ...any) {
	_self.zapLog.Info(fmt.Sprintf(msg, data...))
}

func (_self *SelfLogger) InfoZap(msg string, fields ...zap.Field) {
	_self.zapLog.Log(zapcore.InfoLevel, msg, fields...)
}

func (_self *SelfLogger) Warn(msg string, data ...any) {
	_self.zapLog.Warn(fmt.Sprintf(msg, data...))
}

func (_self *SelfLogger) Error(msg string, data ...any) {
	_self.zapLog.Error(fmt.Sprintf(msg, data...))
}

func (_self *SelfLogger) Fatal(msg string, data ...any) {
	_self.zapLog.Fatal(fmt.Sprintf(msg, data...))
}
func (_self *SelfLogger) Panic(msg string, data ...any) {
	_self.zapLog.Panic(fmt.Sprintf(msg, data...))
}
func (_self *SelfLogger) Write(p []byte) (n int, err error) {
	if level, ok := _self.ctx.Value(static.CtxKeyLevel).(zapcore.Level); ok {
		_self.zapLog.Log(level, fmt.Sprintf("%s", p))
	} else {
		_self.zapLog.Log(_self.zapLog.Level(), fmt.Sprintf("%s", p))
	}
	return len(p), nil
}

func Debug(msg string, data ...any) {
	_log.Debug(fmt.Sprintf(msg, data...))
}

func DebugZap(msg string, fields ...zap.Field) {
	_log.DebugZap(msg, fields...)
}

func Info(msg string, data ...any) {
	_log.Info(fmt.Sprintf(msg, data...))
}

func InfoZap(msg string, fields ...zap.Field) {
	_log.InfoZap(msg, fields...)
}

func Warn(msg string, data ...any) {
	_log.Warn(fmt.Sprintf(msg, data...))
}

func Error(msg string, data ...any) {
	_log.Error(fmt.Sprintf(msg, data...))
}
func ErrorZap(msg string, fields ...zap.Field) {
	_log.zapLog.Error(msg, fields...)
}

func Fatal(msg string, data ...any) {
	_log.Fatal(fmt.Sprintf(msg, data...))
}
func Panic(msg string, data ...any) {
	_log.Panic(fmt.Sprintf(msg, data...))
}
