package load_config

// CronJob 对应 cron.yaml 中的单个任务配置。
type CronJob struct {
	Name          string   `yaml:"name"`
	AutonomousRun bool     `yaml:"autonomous-run"`
	Crontab       string   `yaml:"crontab"`
	Args          []string `yaml:"args"`
}

// CronConfig 对应 cron.yaml。
type CronConfig struct {
	Jobs []CronJob `yaml:"jobs"`
}

// LoadCron 读取 config/cron.yaml。
func LoadCron() (CronConfig, error) {
	var cfg CronConfig
	if err := loadYAML("cron.yaml", &cfg); err != nil {
		return CronConfig{}, err
	}
	return cfg, nil
}
