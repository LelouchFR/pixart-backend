# Pixart Backend

## Table of contents

- [Installation](#Installation)
- [File Structure](#File_Structure)
- [Launch](#Launch)
- [Code Documentation](#Documentation)

## Installation

You can use Docker to run the backend in a container.

You will need:

- Golang to run the whole backend
- MySQL to run the Database

### Golang

#### Windows

Install Golang from the [official website](https://go.dev/doc/install), to check if it's well installed, use the command:

```bash
go version
```

#### GNU/Linux

##### Debian Based

```sh
sudo apt-get update && sudo apt-get -y install golang-go 
```

##### Arch Based

```sh
sudo pacman -Syu && sudo pacman -S go
```

##### Gentoo Based

```sh
sudo emerge --ask dev-lang/go
```

### MySQL

#### Windows

Install MySQL from the official website and start the server.

#### GNU/Linux

```sh
sudo apt-get mysql
sudo pacman -S mysql
sudo emerge --ask dev-db/mysql
```

##### OpenRC Based

```sh
sudo rc-service mysql start
mysql -u root -p -h localhost
```

##### Systemd Based

```sh
sudo systemctl start mysqld.service
mysql -u root -p -h localhost
```

## File Structure

Some files are not shown, it's because they aren't important for the functionning of the backend.

```
pixart-backend
├── cmd/
│   └── server/                 # Entry point for starting the server
│       └── main.go             # Main Go file to start the backend server
├── internal/
│   ├── api/                    # API handlers and routes
│   │   └── routes.go           # Define API routes
│   ├── manager/                # SQL queries and DB access layer
│   │   ├── pixel.go            # Handles SQL queries for pixels
│   │   └── user.go             # Handles SQL queries for users
│   ├── utils/                  # Utility functions (helpers)
│   │    ├── env.go             # Load environment variables
│   │    └── time.go            # Change string to Time.Duration
│   └── websocket/              # Folder that has everything related to Websockets
│       ├── client.go           # Create clients and write messages on the websocket connection
│       ├── events.go           # List of events and structs of the websocket messages
│       ├── manager.go          # Handles CORS and connections to the websocket
│       └── otp.go              # One Time Password creator for security for the websocket
├── migrations/                 # Database migrations folder (SQL scripts)
│   ├── create_database.sql     # SQL file to create the user and the pixel table
│   └── Dockerfile              # file to create the database in the docker container
├── tests/
├── .env                        # Environment variables (DB connection, API keys)
├── go.mod                      # Go module dependencies
├── go.sum                      # Go lock module dependencies
└── Makefile                    # Scripts to run the Backend
```

## Launch

After having installed all the dependencies, you can simply run `make run` to run directly the backend

If you don't have `make`, you can do `go run cmd/server/main.go`. make sure you have mysql running, else it will not run.

## Code Documentation

You can find a very descriptive documentation about every function and it's way of working [here](./.github/DOCUMENTATION.md)
