package config

import (
	"encoding/json"
	"os"
	"slices"
)

type DbType string

const (
	DbTypeMySql    DbType = "mysql"
	DbTypePostgres DbType = "postgres"
)

const ConfigPath = "config.json"

type Config struct {
	Migrations []Migration `json:"migrations"`
}

type Migration struct {
	Name         string        `json:"name"`
	Type         DbType        `json:"type"`
	Active       bool          `json:"active"`
	DropDatabase bool          `json:"dropDatabase"`
	Source       DbCredentials `json:"source"`
	Destination  DbCredentials `json:"destination"`
}

type DbCredentials struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

func LoadConfig() (*Config, error) {
	file, err := os.Open(ConfigPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (cfg *Config) FilterActive() []Migration {
	filtered := slices.DeleteFunc(cfg.Migrations, func(m Migration) bool {
		return !m.Active
	})
	return filtered
}
