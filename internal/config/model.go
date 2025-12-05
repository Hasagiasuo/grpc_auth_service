package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env         string        `yaml:"env" env-default:"local"`
	StoragePath string        `yaml:"storage_path" env-required:"true"`
	TokenTTL    time.Duration `yaml:"token_ttl" env-dafault:"1h"`
	GrpcConfig  GRPCConfig    `yaml:"grpc"`
}

type GRPCConfig struct {
	Port    int           `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

func MustLoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		panic(fmt.Sprintf("Cannot load .env space: %s", err.Error()))
	}
	path_to_config := os.Getenv("config_path")
	var cfg Config
	if err := cleanenv.ReadConfig(path_to_config, &cfg); err != nil {
		panic(fmt.Sprintf("Cannot read config file: %s", err.Error()))
	}
	return &cfg
}
