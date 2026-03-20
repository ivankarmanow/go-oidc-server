package config

import "fmt"

type Config struct {
	Server     ServerConfig
	DB         DBConfig
	Issuer     string
	RSAKeyPath string
}

type ServerConfig struct {
	Host string
	Port int
}

type DBConfig struct {
	DSN string
}

func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

func Load() *Config {
	// TODO: загрузка из yaml/env
	return &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: 1342,
		},
		DB: DBConfig{
			DSN: "oidc.sqlite?_time_format=sqlite",
		},
		Issuer:     "http://localhost:1342",
		RSAKeyPath: "keys/private.pem",
	}
}
