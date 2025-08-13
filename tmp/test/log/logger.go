package main

import (
	"os"
	"path/filepath"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// 日志配置结构体
type Config struct {
	Level      string `yaml:"level"`      // 日志级别: debug, info, warn, error, dpanic, panic, fatal
	Filename   string `yaml:"filename"`   // 日志文件路径
	MaxSize    int    `yaml:"maxSize"`    // 单个日志文件最大大小(MB)
	MaxBackups int    `yaml:"maxBackups"` // 保留旧日志文件的最大数量
	MaxAge     int    `yaml:"maxAge"`     // 保留旧日志文件的最大天数
	Compress   bool   `yaml:"compress"`   // 是否压缩旧日志
	Stdout     bool   `yaml:"stdout"`     // 是否同时输出到控制台
}

var (
	once   sync.Once
	logger *zap.Logger
)

// 初始化日志(全局只需调用一次)
func Init(cfg Config) error {
	var err error
	once.Do(func() {
		// 创建日志目录(如果不存在)
		if cfg.Filename != "" {
			if err = os.MkdirAll(filepath.Dir(cfg.Filename), 0755); err != nil {
				return
			}
		}

		// 设置日志级别
		level := zap.NewAtomicLevel()
		if err = level.UnmarshalText([]byte(cfg.Level)); err != nil {
			return
		}

		// 初始化core
		cores := []zapcore.Core{}
		if cfg.Stdout {
			cores = append(cores, getConsoleCore(level))
		}
		if cfg.Filename != "" {
			cores = append(cores, getFileCore(cfg, level))
		}

		// 创建logger
		core := zapcore.NewTee(cores...)
		logger = zap.New(
			core,
			zap.AddCaller(),
			zap.AddCallerSkip(1), // 包装一层后需要跳过调用栈
			// zap.AddStacktrace(zap.ErrorLevel), // 不打印调用栈
		)
	})

	return err
}

// 获取文件日志core
func getFileCore(cfg Config, level zap.AtomicLevel) zapcore.Core {
	// 日志轮转配置
	lumberJackLogger := &lumberjack.Logger{
		Filename:   cfg.Filename,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}

	// 文件编码器配置
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	return zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(lumberJackLogger),
		level,
	)
}

// 获取控制台日志core
func getConsoleCore(level zap.AtomicLevel) zapcore.Core {
	// 控制台编码器配置
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	return zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig),
		zapcore.AddSync(os.Stdout),
		level,
	)
}

// 获取全局logger实例
func L() *zap.Logger {
	if logger == nil {
		panic("logger not initialized, call Init() first")
	}
	return logger
}

// 便捷方法
func Debug(msg string, fields ...zap.Field) {
	L().Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	L().Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	L().Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	L().Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	L().Fatal(msg, fields...)
}
