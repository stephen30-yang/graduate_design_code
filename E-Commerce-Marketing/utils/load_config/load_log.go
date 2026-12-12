package load_config

import "fmt"

// LogConfig 对应 log.yaml 的 log 节点
type LogConfig struct {
	SupportLevel   []string       `yaml:"supportLevel"`
	EffectiveLevel string         `yaml:"effective_level"`
	Format         string         `yaml:"format"`
	Async          AsyncConfig    `yaml:"async"`
	Output         []OutputConfig `yaml:"output"`
}

// AsyncConfig 异步协程池配置
type AsyncConfig struct {
	Enable            bool     `yaml:"enable"`
	QueueSize         int      `yaml:"queueSize"`
	WorkerNum         int      `yaml:"workerNum"`
	MinWorkers        int      `yaml:"minWorkers"`
	MaxWorkers        int      `yaml:"maxWorkers"`
	ScaleCheckInterval Duration `yaml:"scaleCheckInterval"`
}

// OutputConfig 单个输出目标（console 或 file）
type OutputConfig struct {
	Type       string `yaml:"type"`       // console / file
	Level      string `yaml:"level"`      // 该输出的最低级别
	Path       string `yaml:"path"`       // file 类型时的文件路径
	MaxSize    int    `yaml:"maxSize"`    // 单文件上限，MB
	MaxBackups int    `yaml:"maxBackups"` // 最多保留备份数
	MaxAge     int    `yaml:"maxAge"`     // 保留天数
	Compress   bool   `yaml:"compress"`   // 旧日志是否 gzip
}

type logFile struct {
	Log LogConfig `yaml:"log"`
}

// validLogLevels 仅这五级合法，effective_level 必须是其中之一
var validLogLevels = map[string]bool{
	"debug": true,
	"info":  true,
	"warn":  true,
	"error": true,
	"fatal": true,
}

// LoadLog 读取 config/log.yaml，并校验 effective_level 合法性
func LoadLog() (LogConfig, error) {
	var f logFile
	if err := loadYAML("log.yaml", &f); err != nil {
		return LogConfig{}, err
	}

	if !validLogLevels[f.Log.EffectiveLevel] {
		panic(fmt.Sprintf("invalid effective_level %q in log.yaml, must be one of debug/info/warn/error/fatal", f.Log.EffectiveLevel))
	}

	return f.Log, nil
}
