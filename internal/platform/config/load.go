package config

import (
	"flag"
	"os"

	"github.com/stefanopulze/envconfig"
	"gopkg.in/yaml.v3"
)

const ENV_FILENAME = "./.env"

func Load() (*Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if len(configPath) == 0 {
		flagConfigPath := flag.String("config", "./configs/config.yml", "config file path")
		flag.Parse()
		configPath = *flagConfigPath
	}

	return LoadConfigFrom(configPath)
}

func LoadConfigFrom(path string) (*Config, error) {
	cfg := new(Config)

	if err := loadFromYaml(path, cfg); err != nil {
		return nil, err
	}

	if err := loadDotEnv(); err != nil {
		return nil, err
	}

	if err := envconfig.ReadEnv(cfg); err != nil {
		return nil, err
	}

	configureLogging(cfg.Logging)

	return cfg, nil
}

func loadDotEnv() error {
	if _, err := os.Stat(ENV_FILENAME); os.IsNotExist(err) {
		return nil
	}

	if err := envconfig.ReadDotEnv(ENV_FILENAME); err != nil {
		return err
	}

	return nil
}

func loadFromYaml(path string, cfg *Config) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(content, cfg)
}
