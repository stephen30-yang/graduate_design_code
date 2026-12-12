package load_config

// AppConfig 对应 app.yaml
type AppConfig struct {
	Version string `yaml:"version"`
	Name    string `yaml:"name"`
}

type appFile struct {
	App AppConfig `yaml:"e-commerce-market"`
}

// LoadApp 读取 config/app.yaml
func LoadApp() (AppConfig, error) {
	var f appFile
	if err := loadYAML("app.yaml", &f); err != nil {
		return AppConfig{}, err
	}
	return f.App, nil
}
