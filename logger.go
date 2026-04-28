// logger.go
package gona

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// GlobalLogger 全局日志实例
	GlobalLogger *zap.Logger
	// SugarLogger 全局 Sugar 日志实例（支持 printf 风格）
	SugarLogger *zap.SugaredLogger
)

// LogConfig 日志配置
type LogConfig struct {
	Level      string // 日志级别: debug, info, warn, error, dpanic, panic, fatal
	Encoding   string // 编码格式: console, json
	OutputPath string // 输出路径: stdout, stderr, 或文件路径
}

// DefaultLogConfig 默认日志配置
func DefaultLogConfig() LogConfig {
	return LogConfig{
		Level:      "info",
		Encoding:   "console",
		OutputPath: "stdout",
	}
}

// InitLogger 初始化全局日志器
func InitLogger(config ...LogConfig) error {
	cfg := DefaultLogConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	logger, err := buildLogger(cfg)
	if err != nil {
		return err
	}

	GlobalLogger = logger
	SugarLogger = logger.Sugar()
	return nil
}

// buildLogger 构建日志器
func buildLogger(cfg LogConfig) (*zap.Logger, error) {
	// 解析日志级别
	level := parseLogLevel(cfg.Level)

	// 创建编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:       "time",
		LevelKey:      "level",
		NameKey:       "logger",
		CallerKey:     "caller",
		FunctionKey:   zapcore.OmitKey,
		MessageKey:    "msg",
		StacktraceKey: "stacktrace",
		LineEnding:    zapcore.DefaultLineEnding,

		// 彩色级别编码器
		EncodeLevel: zapcore.CapitalColorLevelEncoder,
		// 自定义时间格式
		EncodeTime: customTimeEncoder,
		// 持续时间编码器
		EncodeDuration: zapcore.StringDurationEncoder,
		// 调用者编码器
		EncodeCaller: zapcore.ShortCallerEncoder,
	}

	// 创建编码器
	var encoder zapcore.Encoder
	if cfg.Encoding == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 创建输出同步器
	writeSyncer := getWriteSyncer(cfg.OutputPath)

	// 创建核心
	core := zapcore.NewCore(
		encoder,
		writeSyncer,
		level,
	)

	// 创建日志器
	logger := zap.New(core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	return logger, nil
}

// customTimeEncoder 自定义时间编码器 - 美观的时间格式
func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
}

// parseLogLevel 解析日志级别字符串
func parseLogLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "dpanic":
		return zapcore.DPanicLevel
	case "panic":
		return zapcore.PanicLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// getWriteSyncer 获取输出同步器
func getWriteSyncer(outputPath string) zapcore.WriteSyncer {
	switch outputPath {
	case "stdout":
		return zapcore.AddSync(os.Stdout)
	case "stderr":
		return zapcore.AddSync(os.Stderr)
	default:
		// 文件输出（可以扩展为支持文件轮转）
		file, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			// 如果文件打开失败，回退到 stdout
			return zapcore.AddSync(os.Stdout)
		}
		return zapcore.AddSync(file)
	}
}

// ============================================================
// 便捷日志函数 - 使用全局日志器
// ============================================================

// Debug 调试日志
func Debug(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Debug(msg, fields...)
	}
}

// Info 信息日志
func Info(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Info(msg, fields...)
	}
}

// Warn 警告日志
func Warn(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Warn(msg, fields...)
	}
}

// Error 错误日志
func Error(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Error(msg, fields...)
	}
}

// DPanic 严重错误日志（开发模式下会 panic）
func DPanic(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.DPanic(msg, fields...)
	}
}

// Panic 恐慌日志
func Panic(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Panic(msg, fields...)
	}
}

// Fatal 致命日志
func Fatal(msg string, fields ...zap.Field) {
	if GlobalLogger != nil {
		GlobalLogger.Fatal(msg, fields...)
	}
}

// ============================================================
// Sugar 风格的便捷日志函数（支持 printf 风格）
// ============================================================

// Debugf 调试日志（printf 风格）
func Debugf(template string, args ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Debugf(template, args...)
	}
}

// Infof 信息日志（printf 风格）
func Infof(template string, args ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Infof(template, args...)
	}
}

// Warnf 警告日志（printf 风格）
func Warnf(template string, args ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Warnf(template, args...)
	}
}

// Errorf 错误日志（printf 风格）
func Errorf(template string, args ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Errorf(template, args...)
	}
}

// ============================================================
// 带结构化字段的日志函数
// ============================================================

// Debugw 调试日志（键值对）
func Debugw(msg string, keysAndValues ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Debugw(msg, keysAndValues...)
	}
}

// Infow 信息日志（键值对）
func Infow(msg string, keysAndValues ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Infow(msg, keysAndValues...)
	}
}

// Warnw 警告日志（键值对）
func Warnw(msg string, keysAndValues ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Warnw(msg, keysAndValues...)
	}
}

// Errorw 错误日志（键值对）
func Errorw(msg string, keysAndValues ...interface{}) {
	if SugarLogger != nil {
		SugarLogger.Errorw(msg, keysAndValues...)
	}
}

// ============================================================
// Context 扩展方法 - 在请求上下文中记录日志
// ============================================================

// Logger 返回与上下文关联的日志器（可选：添加请求 ID 等字段）
func (c *Context) Logger() *zap.Logger {
	if GlobalLogger == nil {
		// 如果未初始化，返回一个默认的 production logger
		logger, _ := zap.NewProduction()
		return logger
	}

	// 可以添加请求相关的字段
	requestID := c.Request.Header.Get("X-Request-ID")
	if requestID != "" {
		return GlobalLogger.With(zap.String("request_id", requestID))
	}

	return GlobalLogger
}

// LogRequest 记录请求信息
func (c *Context) LogRequest(start time.Time) {
	status := c.StatusCode
	if status == 0 {
		status = 200
	}

	duration := time.Since(start)

	c.Logger().Info("HTTP Request",
		zap.Int("status", status),
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("duration", duration.String()),
		zap.String("ip", c.Request.RemoteAddr),
	)
}

// LogError 记录错误信息
func (c *Context) LogError(err error, msg string) {
	c.Logger().Error(msg,
		zap.Error(err),
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
	)
}
