package utils

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type MySQL struct {
    User string
    Password string
    RootPassword string
    Database string
    TestDatabase string
    Host string
    Port int
}

type EnvFile struct {
    MySQL *MySQL
}

func NewEnvFile(file string) (*EnvFile, error) {
    err := godotenv.Load(file)
    if err != nil {
        return nil, err
    }

    port, err := strconv.Atoi(os.Getenv("MYSQL_PORT"))
    if err != nil {
        return nil, err
    }

    env := &EnvFile{
        MySQL: &MySQL {
            User: os.Getenv("MYSQL_USER"),
            Password: os.Getenv("MYSQL_PASSWORD"),
            RootPassword: os.Getenv("MYSQL_ROOT_PASSWORD"),
            Database: os.Getenv("MYSQL_DATABASE"),
            TestDatabase: os.Getenv("MYSQL_TEST_DATABASE"),
            Host: os.Getenv("MYSQL_HOST"),
            Port: port,
        },
    }

    return env, nil
}
