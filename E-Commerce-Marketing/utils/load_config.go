package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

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

// AppConfig 对应 app.yaml
type AppConfig struct {
	Version string `yaml:"version"`
	Name    string `yaml:"name"`
}

type appFile struct {
	App AppConfig `yaml:"e-commerce-market"`
}

// DatabaseConfig 对应 database.yaml
type DatabaseConfig struct {
	Username        string   `yaml:"username"`
	Host            string   `yaml:"host"`
	Port            int      `yaml:"port"`
	Password        string   `yaml:"password"`
	DBName          string   `yaml:"db_name"`
	MaxOpenConns    int      `yaml:"max_open_conns"`
	MaxIdleConns    int      `yaml:"max_idle_conns"`
	ConnMaxLifetime Duration `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime Duration `yaml:"conn_max_idle_time"`
}

type databaseFile struct {
	MySQL map[string]DatabaseConfig `yaml:"mysql"`
}

// CacheConfig 对应 cache.yaml
type CacheConfig struct {
	Username    string   `yaml:"username"`
	Host        string   `yaml:"host"`
	Port        int      `yaml:"port"`
	Password    string   `yaml:"password"`
	DB          int      `yaml:"db"`
	PoolSize    int      `yaml:"pool_size"`
	DialTimeout  Duration `yaml:"dial_timeout"`
	ReadTimeout  Duration `yaml:"read_timeout"`
	WriteTimeout Duration `yaml:"write_timeout"`
}

type cacheFile struct {
	Redis map[string]CacheConfig `yaml:"redis"`
}

// Config 聚合三份配置；Database / Cache 按逻辑名分组，支持多连接
type Config struct {
	App      AppConfig
	Database map[string]DatabaseConfig
	Cache    map[string]CacheConfig
}

// Cfg 全局配置，LoadConfig 成功后可用
var Cfg *Config

// LoadConfig 读取 dir 目录下的 app.yaml / database.yaml / cache.yaml，并写入全局 Cfg
func LoadConfig(dir string) (*Config, error) {
	cfg := &Config{}

	var app appFile
	if err := loadYAML(filepath.Join(dir, "app.yaml"), &app); err != nil {
		return nil, err
	}
	cfg.App = app.App

	var database databaseFile
	if err := loadYAML(filepath.Join(dir, "database.yaml"), &database); err != nil {
		return nil, err
	}
	cfg.Database = database.MySQL

	var cache cacheFile
	if err := loadYAML(filepath.Join(dir, "cache.yaml"), &cache); err != nil {
		return nil, err
	}
	cfg.Cache = cache.Redis

	Cfg = cfg
	return cfg, nil
}

func loadYAML(path string, out any) error {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(bytes, out); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
