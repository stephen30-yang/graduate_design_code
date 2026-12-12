package log

import (
	"fmt"
	"os"
	"strings"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// std 底层 zap 实例，由 Init 构建
var std *zap.Logger

// parseLevel 把配置里的级别字符串解析成 zapcore.Level
func parseLevel(s string) (zapcore.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info":
		return zapcore.InfoLevel, nil
	case "warn":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	case "fatal":
		return zapcore.FatalLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("invalid log level %q", s)
	}
}

// encoderConfig 日志字段编码配置
func encoderConfig(format string) zapcore.EncoderConfig {
	cfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	if strings.EqualFold(format, "json") {
		cfg.EncodeLevel = zapcore.LowercaseLevelEncoder
	}
	return cfg
}

// newEncoder 按 format 创建 text 或 json 编码器
func newEncoder(format string) zapcore.Encoder {
	cfg := encoderConfig(format)
	if strings.EqualFold(format, "json") {
		return zapcore.NewJSONEncoder(cfg)
	}
	return zapcore.NewConsoleEncoder(cfg)
}

// buildLogger 按 log.yaml 的 output 列表构建 zapcore.Core 并组合成 zap.Logger。
// 语义：console 为门槛（>= level），file 为精确匹配（== level）。
func buildLogger(cfg load_config.LogConfig) (*zap.Logger, error) {
	if len(cfg.Output) == 0 {
		return nil, fmt.Errorf("log.yaml has no output configured")
	}

	cores := make([]zapcore.Core, 0, len(cfg.Output))
	for _, out := range cfg.Output {
		lvl, err := parseLevel(out.Level)
		if err != nil {
			return nil, err
		}

		var ws zapcore.WriteSyncer
		switch strings.ToLower(out.Type) {
		case "console":
			ws = zapcore.AddSync(os.Stdout)
		case "file":
			if out.Path == "" {
				return nil, fmt.Errorf("file output requires a path")
			}
			dw, err := newDailyWriter(out, out.MaxAge)
			if err != nil {
				return nil, err
			}
			ws = dw
		default:
			return nil, fmt.Errorf("unknown output type %q", out.Type)
		}

		level := lvl
		var enabler zapcore.LevelEnabler
		if strings.EqualFold(out.Type, "file") {
			enabler = zap.LevelEnablerFunc(func(l zapcore.Level) bool { return l == level })
		} else {
			enabler = zap.LevelEnablerFunc(func(l zapcore.Level) bool { return l >= level })
		}

		cores = append(cores, zapcore.NewCore(newEncoder(cfg.Format), ws, enabler))
	}

	return zap.New(zapcore.NewTee(cores...)), nil
}
