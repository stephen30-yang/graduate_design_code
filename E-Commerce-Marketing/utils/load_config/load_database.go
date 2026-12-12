package load_config

// DatabaseConfig 对应 database.yaml 中单个连接配置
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

// LoadDatabase 读取 config/database.yaml，按逻辑名返回多个连接配置
func LoadDatabase() (map[string]DatabaseConfig, error) {
	var f databaseFile
	if err := loadYAML("database.yaml", &f); err != nil {
		return nil, err
	}
	return f.MySQL, nil
}
