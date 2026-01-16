package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App      AppInfoConfig  `yaml:"app" mapstructure:"app"`
	Logger   LoggerConfig   `yaml:"logger" mapstructure:"logger"`
	Database DatabaseConfig `yaml:"database" mapstructure:"database"`
	Server   ServerConfig   `yaml:"server" mapstructure:"server"`
	JWT      JWTConfig      `yaml:"jwt" mapstructure:"jwt"`
}

type AppInfoConfig struct {
	Name    string `yaml:"name" mapstructure:"name"`
	Version string `yaml:"version" mapstructure:"version"`
}

type LoggerConfig struct {
	LogLevel string `yaml:"log_level" mapstructure:"log_level"`
}

type DatabaseConfig struct {
	Host            string        `yaml:"host" mapstructure:"host"`
	Port            int           `yaml:"port" mapstructure:"port"`
	User            string        `yaml:"user" mapstructure:"user"`
	Password        string        `yaml:"password" mapstructure:"password"`
	DBName          string        `yaml:"db_name" mapstructure:"db_name"`
	SSLMode         string        `yaml:"ssl_mode" mapstructure:"ssl_mode"`
	MaxOpenConns    int           `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
	DSN             string        `yaml:"dsn" omitempty:"true" mapstructure:"dsn"`
	SlavesDSN       []string      `yaml:"slaves_dsn" omitempty:"true" mapstructure:"slaves_dsn"`
}

type ServerConfig struct {
	Addr        string        `yaml:"addr" mapstructure:"addr"`
	Timeout     time.Duration `yaml:"timeout" mapstructure:"timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout" mapstructure:"idle_timeout"`
}

type JWTConfig struct {
	Secret string        `yaml:"secret" mapstructure:"secret"`
	TTL    time.Duration `yaml:"ttl" mapstructure:"ttl"`
}

func NewAppConfig() (*AppConfig, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/app/config")

	if err := viper.ReadInConfig(); err != nil {
		fmt.Println("CONFIG ERROR:", err)
		return nil, err
	}
	fmt.Println("Used config:", viper.ConfigFileUsed())

	var appCfg AppConfig
	err := viper.Unmarshal(&appCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	fmt.Printf("Loaded App config: %+v\n", appCfg.App)
	fmt.Printf("Loaded Server config: %+v\n", appCfg.Server)
	fmt.Printf("Loaded Database config: %+v\n", appCfg.Database)
	fmt.Printf("Loaded Logger config: %+v\n", appCfg.Logger)
	fmt.Printf("Loaded JWT config: %+v\n", appCfg.JWT)

	return &appCfg, nil
}
