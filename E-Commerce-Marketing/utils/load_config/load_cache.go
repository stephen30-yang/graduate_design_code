package load_config

// CacheConfig 对应 cache.yaml 中单个连接配置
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

// LoadCache 读取 config/cache.yaml，按逻辑名返回多个连接配置
func LoadCache() (map[string]CacheConfig, error) {
	var f cacheFile
	if err := loadYAML("cache.yaml", &f); err != nil {
		return nil, err
	}
	return f.Redis, nil
}
