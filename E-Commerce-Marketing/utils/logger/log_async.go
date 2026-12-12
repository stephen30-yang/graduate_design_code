package log

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// logTask 一条待写盘的日志任务
type logTask struct {
	level  zapcore.Level // 日志级别：debug/info/warn/error/fatal
	msg    string        // 日志正文
	fields []zap.Field   // 结构化字段，如 zap.Int64("uid",1001)、zap.String("name","张三")；含自动附加的 trace_id，非 %s/%d 占位符
	time   time.Time     // 日志发生时间，入队时记录，避免异步写盘时的时间偏移
}

// worker 单个消费协程，quit 用于扩容/缩容时通知其退出
type worker struct {
	quit chan struct{} // 通知该 worker 退出（缩容或优雅关闭时发信号）
}

// asyncPool 异步日志协程池
type asyncPool struct {
	taskCh           chan logTask            // 有缓冲任务队列，门面把日志任务丢进来，worker 从这里取
	cfg              load_config.AsyncConfig // 协程池配置（开关/队列大小/worker 上下限/检查间隔）
	mu               sync.Mutex              // 保护 workers 的增删（扩容/缩容/关闭时并发访问）
	workers          []*worker               // 当前存活的 worker 列表，每个 worker 带自己的退出通道
	stopCh           chan struct{}           // 关闭时通知监视任务（monitor）停止
	wg               sync.WaitGroup          // 等待所有 worker 退出，用于优雅关闭时排空队列
	stopped          atomic.Bool             // 关闭标志：确保只关闭一次，且关闭后新日志不再入队
	droppedByLevel   [5]atomic.Int64         // 队列满被丢弃的次数，按 debug/info/warn/error/fatal 分开，索引见 levelIndex
	syncWriteByLevel [5]atomic.Int64         // 队列满同步直写的次数，按 debug/info/warn/error/fatal 分开，索引见 levelIndex
}

// 级别索引，用于按级别分开统计
const (
	idxDebug = iota
	idxInfo
	idxWarn
	idxError
	idxFatal
)

// levelIndex 把五级日志级别映射为 0..4 的数组索引
func levelIndex(l zapcore.Level) int {
	switch l {
	case zapcore.DebugLevel:
		return idxDebug
	case zapcore.InfoLevel:
		return idxInfo
	case zapcore.WarnLevel:
		return idxWarn
	case zapcore.ErrorLevel:
		return idxError
	case zapcore.FatalLevel:
		return idxFatal
	default:
		return idxInfo
	}
}

// newAsyncPool 创建协程池，按初始 workerNum 启动 worker 和监视任务
func newAsyncPool(cfg load_config.AsyncConfig) *asyncPool {
	p := &asyncPool{
		taskCh:  make(chan logTask, cfg.QueueSize),
		cfg:     cfg,
		stopCh:  make(chan struct{}),
		workers: make([]*worker, 0, cfg.WorkerNum),
	}
	for i := 0; i < cfg.WorkerNum; i++ {
		p.addWorker()
	}
	go p.monitor()
	return p
}

// addWorker 启动一个消费协程
func (p *asyncPool) addWorker() {
	w := &worker{quit: make(chan struct{})}
	p.workers = append(p.workers, w)
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		for {
			select {
			case task := <-p.taskCh:
				writeTask(task)
			case <-w.quit:
				// 退出前先尽力排空队列里已有的任务，避免丢失
				for {
					select {
					case task := <-p.taskCh:
						writeTask(task)
					default:
						return
					}
				}
			}
		}
	}()
}

// submit 入队：满队列时按级别降级——ERROR/FATAL 同步直写，其余丢弃并计数
func (p *asyncPool) submit(task logTask) {
	if p.stopped.Load() {
		p.syncFallback(task)
		return
	}
	select {
	case p.taskCh <- task:
	default:
		p.syncFallback(task) // 如果队列满了就降级
	}
}

// syncFallback 队列满/已停止时的降级处理，按级别分开计数
func (p *asyncPool) syncFallback(task logTask) {
	idx := levelIndex(task.level)
	if task.level >= zapcore.ErrorLevel {
		p.syncWriteByLevel[idx].Add(1)
		writeTask(task) // ERROR/FATAL 保证落盘，同步直写一次
	} else {
		p.droppedByLevel[idx].Add(1)
	}
}

// monitor 监视任务：定期检查队列积压，动态增减 worker，始终维持在下限与上限之间
func (p *asyncPool) monitor() {
	interval := p.cfg.ScaleCheckInterval.Duration
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 根据队列占用率调整 worker 数量：
			// >= 80% 扩容一个（不超过 maxWorkers），<= 20% 缩容一个（不低于 minWorkers）
			usage := float64(len(p.taskCh)) / float64(cap(p.taskCh))
			p.mu.Lock()
			switch {
			case usage >= 0.8 && len(p.workers) < p.cfg.MaxWorkers:
				p.addWorker()
			case usage <= 0.2 && len(p.workers) > p.cfg.MinWorkers:
				w := p.workers[len(p.workers)-1]
				p.workers = p.workers[:len(p.workers)-1]
				close(w.quit)
			}
			p.mu.Unlock()
		case <-p.stopCh:
			return
		}
	}
}

// sync 优雅关闭：置停止标志 → 通知 worker 退出 → 等待排空 → 刷盘
func (p *asyncPool) sync() {
	if !p.stopped.CompareAndSwap(false, true) {
		return
	}
	close(p.stopCh)

	p.mu.Lock()
	for _, w := range p.workers {
		close(w.quit)
	}
	p.workers = nil
	p.mu.Unlock()

	p.wg.Wait()
	if std != nil {
		_ = std.Sync()
	}
}

// writeTask 由 worker 或同步降级路径调用，真正写入 zap
func writeTask(task logTask) {
	if std == nil {
		return
	}
	if ce := std.Check(task.level, task.msg); ce != nil {
		ce.Time = task.time
		ce.Write(task.fields...)
	}
}
