// Package logger 日志组件（对应 Java 版 slf4j + logback）。
package logger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var log *zap.Logger

// Init 初始化日志：同时输出到控制台与滚动文件
func Init(level, path string) {
	if path == "" {
		path = "storage/logs"
	}
	_ = os.MkdirAll(path, os.ModePerm)

	lv := zapcore.InfoLevel
	switch level {
	case "debug":
		lv = zapcore.DebugLevel
	case "info":
		lv = zapcore.InfoLevel
	case "warn":
		lv = zapcore.WarnLevel
	case "error":
		lv = zapcore.ErrorLevel
	}

	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000"),
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
	}

	console := zapcore.NewCore(zapcore.NewConsoleEncoder(encoderCfg), zapcore.AddSync(os.Stdout), lv)
	file := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(&lumberjack.Logger{
			Filename:   filepath.Join(path, "ruoyi-go.log"),
			MaxSize:    100, // MB
			MaxBackups: 10,
			MaxAge:     30, // 天
			Compress:   false,
		}),
		lv,
	)

	log = zap.New(zapcore.NewTee(console, file), zap.AddCaller(), zap.AddCallerSkip(0))
}

// L 获取全局 logger
func L() *zap.Logger {
	if log == nil {
		Init("info", "storage/logs")
	}
	return log
}

// Info 信息日志
func Info(msg string, fields ...zap.Field) { L().Info(msg, fields...) }

// Error 错误日志
func Error(msg string, fields ...zap.Field) { L().Error(msg, fields...) }

// Debug 调试日志
func Debug(msg string, fields ...zap.Field) { L().Debug(msg, fields...) }

// Warn 警告日志
func Warn(msg string, fields ...zap.Field) { L().Warn(msg, fields...) }
