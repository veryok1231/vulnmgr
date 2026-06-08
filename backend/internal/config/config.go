package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App      App      `mapstructure:"app"`
	Database Database `mapstructure:"database"`
	JWT      JWT      `mapstructure:"jwt"`
	Upload   Upload   `mapstructure:"upload"`
	Admin    Admin    `mapstructure:"admin"`
}

type App struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type Database struct {
	Driver     string `mapstructure:"driver"`
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	User       string `mapstructure:"user"`
	Password   string `mapstructure:"password"`
	Name       string `mapstructure:"name"`
	SQLitePath string `mapstructure:"sqlite_path"`
}

type JWT struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

type Upload struct {
	Dir   string `mapstructure:"dir"`
	MaxMB int    `mapstructure:"max_mb"`
}

type Admin struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Email    string `mapstructure:"email"`
}

var global *AppConfig

// Load 加载配置：先读 config.yaml，再用环境变量覆盖
func Load() (*AppConfig, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")
	v.SetEnvPrefix("")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 默认值
	v.SetDefault("app.port", "8080")
	v.SetDefault("app.mode", "debug")
	v.SetDefault("database.driver", "mysql")
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 3306)
	v.SetDefault("database.user", "vulnmgr")
	v.SetDefault("database.password", "vulnpass")
	v.SetDefault("database.name", "vulnmgr")
	v.SetDefault("database.sqlite_path", "./data.db")
	v.SetDefault("jwt.secret", "change-me-please")
	v.SetDefault("jwt.expire_hours", 72)
	v.SetDefault("upload.dir", "./uploads")
	v.SetDefault("upload.max_mb", 20)
	v.SetDefault("admin.username", "admin")
	v.SetDefault("admin.password", "admin123")
	v.SetDefault("admin.email", "admin@vulnmgr.local")

	if err := v.ReadInConfig(); err != nil {
		// 配置文件不存在不致命，按 env/默认值走
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var c AppConfig
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	// 关键 env 直接覆盖
	if v.IsSet("APP_PORT") {
		c.App.Port = v.GetString("APP_PORT")
	}
	if v.IsSet("DB_HOST") {
		c.Database.Host = v.GetString("DB_HOST")
	}
	if v.IsSet("DB_PORT") {
		c.Database.Port = v.GetInt("DB_PORT")
	}
	if v.IsSet("DB_USER") {
		c.Database.User = v.GetString("DB_USER")
	}
	if v.IsSet("DB_PASSWORD") {
		c.Database.Password = v.GetString("DB_PASSWORD")
	}
	if v.IsSet("DB_NAME") {
		c.Database.Name = v.GetString("DB_NAME")
	}
	if v.IsSet("JWT_SECRET") {
		c.JWT.Secret = v.GetString("JWT_SECRET")
	}
	if v.IsSet("UPLOAD_DIR") {
		c.Upload.Dir = v.GetString("UPLOAD_DIR")
	}
	if v.IsSet("MAX_UPLOAD_MB") {
		c.Upload.MaxMB = v.GetInt("MAX_UPLOAD_MB")
	}

	global = &c
	return &c, nil
}

func Get() *AppConfig { return global }
