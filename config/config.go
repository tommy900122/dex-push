package config

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"log"
)

type KafkaConfig struct {
	Brokers         []string `mapstructure:"brokers"`
	CompressionType string   `mapstructure:"compression_type"`
	MaxRetryTime    int      `mapstructure:"max_retry_time"`
	TimeOut         int      `mapstructure:"time_out"`
	MaxBytesSize    int      `mapstructure:"max_bytes_size"`
	Topic           string   `mapstructure:"topic"`
}

type Config struct {
	PushNumber uint64      `mapstructure:"push_number"`
	Kafka      KafkaConfig `mapstructure:"kafka"`
}

func GetConfig(cfgFile string) *Config {
	if cfgFile == "" {
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.SetConfigName("config")
	} else {
		viper.SetConfigFile(cfgFile)
	}
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Read config file error", zap.Error(err))
	}

	var _config Config
	if err := viper.Unmarshal(&_config); err != nil {
		log.Fatal("failed to unmarshal config", zap.Error(err))
	}

	return &_config
}
