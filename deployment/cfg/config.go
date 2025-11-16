package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	KafkaBrokers []string `mapstructure:"kafka_brokers"`
	KafkaTopic   string   `mapstructure:"kafka_topic"`
	KafkaGroupID string   `mapstructure:"kafka_group_id"`

	CoinDeskAPIURL string `mapstructure:"coindesk_api_url"`

	HTTPAddr string `mapstructure:"http_addr"`

	FetchInterval   time.Duration `mapstructure:"fetch_interval"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

var v *viper.Viper

func init() {
	v = viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./deployment/config")
	v.AddConfigPath("./deployment/cfg")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")
}

func NewConfig() *Config {
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		panic(fmt.Errorf("unable to decode config into struct: %w", err))
	}

	return &config
}

func (c *Config) PostgresDSN() string {
	connString := v.GetString("connection_string")
	return connString
}

func GetViper() *viper.Viper {
	return v
}
