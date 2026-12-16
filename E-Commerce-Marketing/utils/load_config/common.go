package load_config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// configDir 项目统一的配置目录。环境切换由脚本把对应配置复制到此目录，
// 因此包内固定读取该目录，调用方无需传参。
const configDir = "config"

// Duration 支持 yaml 中 "3s" / "5m" 这类时长写法
type Duration struct {
	time.Duration
}

// UnmarshalYAML 实现 yaml.v3 的自定义解码
func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	parsed, err := time.ParseDuration(node.Value)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", node.Value, err)
	}
	d.Duration = parsed
	return nil
}

// loadYAML 读取 configDir 下指定 yaml 文件并反序列化到 out，供包内各 load 文件复用
func loadYAML(filename string, out any) error {
	path := filepath.Join(configDir, filename)
	bytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(bytes, out); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

// Config 聚合所有配置
type Config struct {
	App      AppConfig
	Database map[string]DatabaseConfig
	Cache    map[string]CacheConfig
	Log      LogConfig
	Cron     CronConfig
}

// Cfg 全局配置，LoadAll 成功后可用
var Cfg *Config

// LoadAll 一次性加载全部配置（app/database/cache/log/cron），写入全局 Cfg
func LoadAll() (*Config, error) {
	cfg := &Config{}

	app, err := LoadApp()
	if err != nil {
		return nil, err
	}
	cfg.App = app

	db, err := LoadDatabase()
	if err != nil {
		return nil, err
	}
	cfg.Database = db

	cache, err := LoadCache()
	if err != nil {
		return nil, err
	}
	cfg.Cache = cache

	logCfg, err := LoadLog()
	if err != nil {
		return nil, err
	}
	cfg.Log = logCfg

	cronCfg, err := LoadCron()
	if err != nil {
		return nil, err
	}
	cfg.Cron = cronCfg

	Cfg = cfg
	return cfg, nil
}
