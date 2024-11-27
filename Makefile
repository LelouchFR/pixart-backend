MainFile=cmd/server/main.go

setup:
	sudo systemctl start mysqld.service

build:
	go build -o bin/backend $(MainFile)

run:
	go run $(MainFile)

compile:
	echo "Compiling backend for FreeBSD"
	GOOS=freebsd GOARCH=386 go build -o bin/backend-freebsd-386 $(MainFile)
	echo "Compiling backend for Linux"
	GOOS=linux GOARCH=386 go build -o bin/backend-linux-386 $(MainFile)
	echo "Compiling backend for Windows"
	GOOS=windows GOARCH=386 go build -o bin/backend-windows-386 $(MainFile)
	echo "Everything compiled correctly"

test:
	@echo "Running unit tests..."
	go test ./... -cover -v

dump:
	sudo systemctl stop mysqld.service

all: setup run dump
