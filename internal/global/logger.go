package global

import (
	"os"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func InitLogger(env string) error {
	// 确保肯定存在 不存在自动创建
	os.MkdirAll("logs", 0755)
	// Go时间格式化  定参考时间 2006-01-02 15:04:05 表示 年-月-日 时:分:秒
	timeEncoder := zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")

	var core zapcore.Core

	if env == "prod" || env == "pre" {
		// 普通日志按天切割，app-20260225.log、app-20260226.log...
		appWriter, err := rotatelogs.New(
			"logs/app-%Y%m%d.log",
			rotatelogs.WithMaxAge(30*24*time.Hour),      // 只保留最近 30 天，更早的自动删除
			rotatelogs.WithRotationTime(24*time.Hour),   // 每天零点切换新文件
			rotatelogs.WithRotationSize(1000*1024*1024), // 单文件超过 1000MB 也切一次
		)
		if err != nil {
			return err
		}

		// 错误日志单独文件，方便排查问题
		errorWriter, err := rotatelogs.New(
			"logs/error-%Y%m%d.log",
			rotatelogs.WithMaxAge(30*24*time.Hour),
			rotatelogs.WithRotationTime(24*time.Hour),
			rotatelogs.WithRotationSize(50*1024*1024), // error 日志超 50MB 切一次
		)
		if err != nil {
			return err
		}

		// 生产环境用 JSON 格式，方便日志采集系统（如 ELK）解析
		// 定义配置器
		encoderCfg := zap.NewProductionEncoderConfig()
		encoderCfg.TimeKey = "time"                          // 时间字段名
		encoderCfg.EncodeTime = timeEncoder                  // 时间格式
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder // INFO/ERROR（无颜色）
		encoder := zapcore.NewJSONEncoder(encoderCfg)
		// zapcore.NewTee 把日志同时写到多个地方（类似多路复用）
		core = zapcore.NewTee(
			// Info 及以上 → 写到 app 日志文件
			zapcore.NewCore(encoder, zapcore.AddSync(appWriter), zap.InfoLevel),
			// Error 及以上 → 额外写到 error 日志文件（方便快速定位错误）
			zapcore.NewCore(encoder, zapcore.AddSync(errorWriter), zap.ErrorLevel),
			// Info 及以上 → 同时输出到控制台
			zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zap.InfoLevel),
		)
	} else {
		appWriter, err := rotatelogs.New(
			"logs/app-%Y%m%d.log",
			rotatelogs.WithMaxAge(7*24*time.Hour), // 开发环境只保留 7 天
			rotatelogs.WithRotationTime(24*time.Hour),
			rotatelogs.WithRotationSize(50*1024*1024),
		)
		if err != nil {
			return err
		}

		errorWriter, err := rotatelogs.New(
			"logs/error-%Y%m%d.log",
			rotatelogs.WithMaxAge(7*24*time.Hour),
			rotatelogs.WithRotationTime(24*time.Hour),
			rotatelogs.WithRotationSize(20*1024*1024),
		)
		if err != nil {
			return err
		}
		encoderCfg := zap.NewDevelopmentEncoderConfig()
		encoderCfg.TimeKey = "time"
		encoderCfg.EncodeTime = timeEncoder
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder // 彩色级别：DEBUG/INFO/ERROR
		encoder := zapcore.NewConsoleEncoder(encoderCfg)

		core = zapcore.NewTee(
			// Debug 及以上全打 → 写文件
			zapcore.NewCore(encoder, zapcore.AddSync(appWriter), zap.DebugLevel),
			// Error 及以上 → 单独写 error 文件
			zapcore.NewCore(encoder, zapcore.AddSync(errorWriter), zap.ErrorLevel),
			// Debug 及以上 → 彩色输出到控制台
			zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zap.DebugLevel),
		)
	}
	// zap.AddCaller() 显示调用日志的文件名和行号，方便定位代码位置
	// zap.AddStacktrace(zap.ErrorLevel) 只在 Error 及以上级别打印堆栈
	l := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
	// 注册为全局 logger
	zap.ReplaceGlobals(l)
	return nil

}
