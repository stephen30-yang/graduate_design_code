package infrastructure

import (
	"fmt"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DBs 所有数据库连接，按 yaml 中的逻辑名索引
var DBs map[string]*gorm.DB

// InitMySQL 按配置名初始化多个 GORM 连接，连接池参数由 database/sql 管理
func InitMySQL(cfgs map[string]load_config.DatabaseConfig) error {
	DBs = make(map[string]*gorm.DB, len(cfgs))
	for name, cfg := range cfgs {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			return fmt.Errorf("connect mysql [%s]: %w", name, err)
		}

		sqlDB, err := db.DB()
		if err != nil {
			return fmt.Errorf("get sql.DB [%s]: %w", name, err)
		}
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
		sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime.Duration)
		sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime.Duration)

		DBs[name] = db
	}
	return nil
}

// DB 返回默认连接（逻辑名 default）
func DB() *gorm.DB {
	return DBs["default"]
}

// GetDB 按逻辑名返回指定连接，名字不存在返回 nil
func GetDB(name string) *gorm.DB {
	return DBs[name]
}
