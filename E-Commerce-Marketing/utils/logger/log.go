package log

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	pool           *asyncPool
	effectiveLevel zapcore.Level
	initOnce       sync.Once
	initErr        error
)

// Init 初始化日志系统：需先调用 load_config.LoadAll()。重复调用只生效一次。
func Init() error {
	initOnce.Do(func() {
		if load_config.Cfg == nil {
			initErr = fmt.Errorf("log.Init called before load_config.LoadAll()")
			return
		}
		cfg := load_config.Cfg.Log

		built, err := buildLogger(cfg)
		if err != nil {
			initErr = err
			return
		}
		std = built

		effectiveLevel, _ = parseLevel(cfg.EffectiveLevel)

		if cfg.Async.Enable {
			pool = newAsyncPool(cfg.Async)
		}
	})
	return initErr
}

// nowFunc 抽象当前时间，便于测试替换
var nowFunc = func() time.Time { return time.Now() }

// log 统一入口：先按 effective_level 过滤，再附加 trace_id，最后入队或同步写
func log(ctx context.Context, level zapcore.Level, msg string, fields ...zap.Field) {
	if level < effectiveLevel {
		return
	}
	if id := TraceIDFrom(ctx); id != "" {
		fields = append(fields, zap.String("trace_id", id))
	}

	task := logTask{level: level, msg: msg, fields: fields, time: nowFunc()}
	if pool != nil {
		pool.submit(task)
		return
	}
	writeTask(task) // 未启用异步，同步直写
}

func Debug(ctx context.Context, msg string, fields ...zap.Field) { log(ctx, zapcore.DebugLevel, msg, fields...) }
func Info(ctx context.Context, msg string, fields ...zap.Field)  { log(ctx, zapcore.InfoLevel, msg, fields...) }
func Warn(ctx context.Context, msg string, fields ...zap.Field)  { log(ctx, zapcore.WarnLevel, msg, fields...) }
func Error(ctx context.Context, msg string, fields ...zap.Field) { log(ctx, zapcore.ErrorLevel, msg, fields...) }

// Fatal 仅按 FATAL 级别写日志，不调用 os.Exit，进程生命周期由调用方掌控
func Fatal(ctx context.Context, msg string, fields ...zap.Field) { log(ctx, zapcore.FatalLevel, msg, fields...) }

// Sync 排空队列并刷盘，程序退出前调用
func Sync() {
	if pool != nil {
		pool.sync()
	}
}

// LevelStats 单个级别的降级统计
type LevelStats struct {
	Dropped   int64 // 队列满被丢弃的次数
	SyncWrite int64 // 队列满同步直写的次数
}

// StatsInfo 按级别分开的降级统计快照
type StatsInfo struct {
	Debug LevelStats
	Info  LevelStats
	Warn  LevelStats
	Error LevelStats
	Fatal LevelStats
}

// Stats 返回按级别分开的降级统计快照，便于监控
func Stats() StatsInfo {
	if pool == nil {
		return StatsInfo{}
	}
	return StatsInfo{
		Debug: LevelStats{pool.droppedByLevel[idxDebug].Load(), pool.syncWriteByLevel[idxDebug].Load()},
		Info:  LevelStats{pool.droppedByLevel[idxInfo].Load(), pool.syncWriteByLevel[idxInfo].Load()},
		Warn:  LevelStats{pool.droppedByLevel[idxWarn].Load(), pool.syncWriteByLevel[idxWarn].Load()},
		Error: LevelStats{pool.droppedByLevel[idxError].Load(), pool.syncWriteByLevel[idxError].Load()},
		Fatal: LevelStats{pool.droppedByLevel[idxFatal].Load(), pool.syncWriteByLevel[idxFatal].Load()},
	}
}
