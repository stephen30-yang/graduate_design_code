package load_config

// AppConfig 对应 app.yaml
type AppConfig struct {
	Version string    `yaml:"version"`
	Name    string    `yaml:"name"`
	JWT     JWTConfig `yaml:"jwt"`
}

// JWTConfig 前端用户登录 token 配置
type JWTConfig struct {
	Secret      string `yaml:"secret"`       // HMAC 签名密钥
	ExpireHours int    `yaml:"expire_hours"` // token 有效期（小时）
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
