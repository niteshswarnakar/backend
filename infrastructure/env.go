package infrastructure

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Env struct {
	APPLICATION_PORT string `mapstructure:"APPLICATION_PORT" json:"APPLICATION_PORT" yaml:"APPLICATION_PORT"`

	DB_USER     string `mapstructure:"DB_USER" json:"DB_USER" yaml:"DB_USER"`
	DB_PASSWORD string `mapstructure:"DB_PASSWORD" json:"DB_PASSWORD" yaml:"DB_PASSWORD"`
	DB_HOST     string `mapstructure:"DB_HOST" json:"DB_HOST" yaml:"DB_HOST"`
	DB_PORT     string `mapstructure:"DB_PORT" json:"DB_PORT" yaml:"DB_PORT"`
	DB_NAME     string `mapstructure:"DB_NAME" json:"DB_NAME" yaml:"DB_NAME"`
	DB_SSLMODE  string `mapstructure:"DB_SSLMODE" json:"DB_SSLMODE" yaml:"DB_SSLMODE"`
}

func NewEnv() *Env {
	vip := viper.New()

	// config.yaml
	vip.SetConfigName("config")
	vip.SetConfigType("yaml")
	vip.AddConfigPath(".")

	vip.AutomaticEnv()

	for _, k := range []string{
		"APPLICATION_PORT",
		"DB_USER", "DB_PASSWORD", "DB_HOST", "DB_PORT", "DB_NAME", "DB_SSLMODE",
		"ENABLE_LOGGER", "LOGGER_LEVEL",
	} {
		_ = vip.BindEnv(k)
	}

	if err := vip.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			logrus.Warn("Config file not found")
		} else {
			panic(err)
		}
	}

	mergeDotEnv(vip)

	var env Env
	err := vip.Unmarshal(&env)
	if err != nil {
		panic(err)
	}

	return &env
}

func mergeDotEnv(vip *viper.Viper) {
	dotenv := viper.New()
	dotenv.SetConfigFile(".env")
	dotenv.SetConfigType("env")

	if err := dotenv.ReadInConfig(); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logrus.Warnf("Failed to read .env file: %v", err)
		}
		return
	}

	if err := vip.MergeConfigMap(dotenv.AllSettings()); err != nil {
		logrus.Warnf("Failed to merge .env settings: %v", err)
	}
}

func (e *Env) GetDBConnectionString() string {
	sslmode := e.DB_SSLMODE
	if sslmode == "" {
		sslmode = "require"
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Kathmandu",
		e.DB_HOST, e.DB_PORT, e.DB_USER, e.DB_PASSWORD, e.DB_NAME, sslmode,
	)
}
