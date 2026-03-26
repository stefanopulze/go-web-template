package config

import "go-web-template/internal/platform/server"

type Config struct {
	Logging LogConfig     `yaml:"logging"`
	Server  server.Config `yaml:"server"`
}
