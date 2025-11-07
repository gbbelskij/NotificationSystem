package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env                string `yaml:"env" env:"ENV" env-required:"true"`
	PostgresConnString string `yaml:"postgres_conn_string" env:"POSTGRES_CONN_STRING" env-required:"true"`
	RedisAddress       string `yaml:"redis_address" env:"REDIS_ADDRESS" env-required:"true"`
	JWTSecret          string `yaml:"jwt_secret" env:"JWT_SECRET" env-required:"true"`
	BotToken           string `yaml:"bot_token"`
	HTTPServer         `yaml:"http_server"`
	Kafka              `yaml:"kafka"`
}

type HTTPServer struct {
	Address string `yaml:"address" env:"HTTP_ADDRESS" env-required:"true"`
}

type Kafka struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	Topic   string   `yaml:"topic" env:"KAFKA_TOPIC" env-default:"notidications-topic"`
	GroupID string   `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"notification-service"`
}

func MustLoad() *Config {
	cfgPath := os.Getenv("CONFIG_PATH")

	if cfgPath == "" {
		log.Fatal("Invalid config path")
	}

	if _, err := os.Stat(cfgPath); err != nil {
		log.Fatal("Empty config")
	}

	var cfg Config

	if err := cleanenv.ReadConfig(cfgPath, &cfg); err != nil {
		log.Fatal("Failed to read config", err)
	}

	return &cfg
}
