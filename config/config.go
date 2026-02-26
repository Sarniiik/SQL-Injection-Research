package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
)

type (
	DBConf struct {
		Host     string
		Port     string
		Username string
		Password string
		DBName   string
	}
)

func NewDBConf() (*DBConf, error) {

	err := godotenv.Load()

	if err != nil {

		panic(err)
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	username := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	return &DBConf{
		Host:     host,
		Port:     port,
		Username: username,
		Password: pass,
		DBName:   dbName,
	}, nil

}

func (dc *DBConf) ConnectionString() string {

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dc.Username, dc.Password, dc.Host, dc.Port, dc.DBName)
}
