package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用全局配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	WebDir       string `mapstructure:"web_dir"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN   string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret        string `mapstructure:"secret"`
	ExpireHours  int    `mapstructure:"expire_hours"`
	Issuer       string `mapstructure:"issuer"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Output string `mapstructure:"output"`
}

// Load 读取并合并配置：先加载默认值，再用环境变量覆盖
func Load() (*Config, error) {
	v := viper.New()
	setDefaults(v)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.web_dir", "web")
	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "city.db")
	v.SetDefault("jwt.secret", "city-generator-secret-key-2024")
	v.SetDefault("jwt.expire_hours", 72)
	v.SetDefault("jwt.issuer", "city-generator")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.output", "stdout")
}
