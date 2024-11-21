package utils

import (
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

func NewEnvFile(file string) (*EnvFile, error) {
    err := godotenv.Load(file)
    if err != nil {
        return nil, err
    }

    env := &EnvFile{
        MySQL: &MySQL {
            User: os.Getenv("MYSQLUSER"),
            Password: os.Getenv("MYSQLPASSWD"),
            Database: os.Getenv("MYSQLDB"),
            TestDatabase: os.Getenv("MYSQLTDB"),
        },
    }

    return env, nil
}
