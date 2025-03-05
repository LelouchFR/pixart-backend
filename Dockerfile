FROM golang:latest AS builder

WORKDIR /app
COPY cmd/server/main.go /app/cmd/server/main.go
COPY internal/ /app/internal/
COPY go.mod /app/go.mod
COPY go.sum /app/go.sum
COPY .env /app/.env
COPY server.crt /app/server.crt
COPY server.key /app/server.key

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix nocgo -ldflags="-s -w" -o pixart_backend ./cmd/server/main.go

RUN chmod +x /app/pixart_backend

EXPOSE 8080

ENTRYPOINT ["/app/pixart_backend"]
