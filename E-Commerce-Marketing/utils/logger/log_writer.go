package log

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
	"gopkg.in/natefinch/lumberjack.v2"
)

// dateLayout 日志文件按天切分的日期格式
const dateLayout = "2006-01-02"

// dailyWriter 按天切分日志文件：当天日志写入 xxx.YYYY-MM-DD.log，
// 跨天自动切换到新文件，并清理超过 retainDays 天的历史文件。
// 单文件内部的按大小轮转与压缩仍交给 lumberjack。
type dailyWriter struct {
	dir         string // 日志目录
	prefix      string // 文件名前缀，例如 info
	retainDays  int    // 保留天数
	maxSize     int    // 单文件上限 MB
	maxBackups  int    // 单文件内轮转备份数
	compress    bool   // 旧文件是否 gzip

	mu      sync.Mutex
	current *lumberjack.Logger
	curDate string
}

// newDailyWriter 根据 file 类型的 output 配置创建按天写入器
func newDailyWriter(out load_config.OutputConfig, retainDays int) (*dailyWriter, error) {
	dir := filepath.Dir(out.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir %s: %w", dir, err)
	}
	return &dailyWriter{
		dir:        dir,
		prefix:     strings.TrimSuffix(filepath.Base(out.Path), filepath.Ext(out.Path)),
		retainDays: retainDays,
		maxSize:    out.MaxSize,
		maxBackups: out.MaxBackups,
		compress:   out.Compress,
	}, nil
}

// Write 实现 io.Writer：日期变化时切换文件，再写入
func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	today := time.Now().Format(dateLayout)
	if w.current == nil || w.curDate != today {
		w.rotate(today)
	}
	return w.current.Write(p)
}

// rotate 切换到当天的日志文件，并清理过期文件
func (w *dailyWriter) rotate(today string) {
	if w.current != nil {
		_ = w.current.Close()
	}
	w.current = &lumberjack.Logger{
		Filename:   w.filePath(today),
		MaxSize:    w.maxSize,
		MaxBackups: w.maxBackups,
		MaxAge:     w.retainDays,
		Compress:   w.compress,
	}
	w.curDate = today
	w.cleanup()
}

// filePath 生成某天的日志文件路径，例如 /data1/logs/info/info.2026-12-12.log
func (w *dailyWriter) filePath(day string) string {
	name := fmt.Sprintf("%s.%s.log", w.prefix, day)
	return filepath.Join(w.dir, name)
}

// cleanup 删除超过 retainDays 天的日志文件（按文件名中的日期判断）
func (w *dailyWriter) cleanup() {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -w.retainDays)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		day := w.dateFromName(name)
		if day == "" {
			continue
		}
		t, err := time.ParseInLocation(dateLayout, day, time.Local)
		if err != nil {
			continue
		}
		if t.Before(cutoff) {
			_ = os.Remove(filepath.Join(w.dir, name))
		}
	}
}

// dateFromName 从文件名 prefix.YYYY-MM-DD.log（含 lumberjack 轮转后缀）中提取日期
func (w *dailyWriter) dateFromName(name string) string {
	tag := w.prefix + "."
	if !strings.HasPrefix(name, tag) {
		return ""
	}
	rest := strings.TrimPrefix(name, tag)
	if len(rest) < len(dateLayout) {
		return ""
	}
	return rest[:len(dateLayout)]
}

// Sync 实现 zapcore.WriteSyncer。lumberjack 直接落盘，无需额外刷新。
func (w *dailyWriter) Sync() error {
	return nil
}

// Close 关闭当前文件
func (w *dailyWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.current != nil {
		return w.current.Close()
	}
	return nil
}
