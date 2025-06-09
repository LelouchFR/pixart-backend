.DEFAULT_GOAL := all

MainFile=cmd/server/main.go

all: start test run

start:
	sudo systemctl start docker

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

run:
	# opening 5 backends to prevent crashes, need to fix random crashes
	docker compose up -d --build --scale backend=5
	docker compose logs -f

stop:
	docker compose down -v

stop_services:
	sudo systemctl stop docker.socket
	sudo systemctl stop docker
