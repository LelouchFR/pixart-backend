package utils

import (
    "log"
    "os"
	"github.com/joho/godotenv"
)

type MySQL struct {
    User string
    Password string
    Database string
    TestDatabase string
}

type EnvFile struct {
    MySQL *MySQL
}

func NewEnvFile(file string) *EnvFile {
    err := godotenv.Load(file)
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    env := &EnvFile{
        MySQL: &MySQL {
            User: os.Getenv("MYSQLUSER"),
            Password: os.Getenv("MYSQLPASSWD"),
            Database: os.Getenv("MYSQLDB"),
            TestDatabase: os.Getenv("MYSQLTDB"),
        },
    }

    return env
}
