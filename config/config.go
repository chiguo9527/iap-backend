// config/config.go
package config

import (
	"log"
	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	GooglePlay GooglePlayConfig `mapstructure:"google_play"`
	AppStore   AppStoreConfig   `mapstructure:"app_store"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type GooglePlayConfig struct {
	ServiceAccountKeyPath string `mapstructure:"service_account_key_path"`
	PackageName           string `mapstructure:"package_name"`
	PublicKey             string `mapstructure:"public_key"`
}

type AppStoreConfig struct {
	SharedSecret  string `mapstructure:"shared_secret"`
	ProductionURL string `mapstructure:"production_url"`
	SandboxURL    string `mapstructure:"sandbox_url"`
}

var AppConfig *Config

func LoadConfig(configPath string) error {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return err
	}

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		return err
	}

	log.Println("配置加载成功")
	return nil
}