package database

import (
	"os"

	_ "github.com/joho/godotenv/autoload"
)

type DBConfig struct {
	Username string
	Password string
	Domain   string
	Port     string
	DBname   string
}

func loadDBConfig() *DBConfig {
	return &DBConfig{
		Username: os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Domain:   os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		DBname:   os.Getenv("DB_NAME"),
	}
}
