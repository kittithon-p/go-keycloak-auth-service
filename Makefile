.PHONY: swagger run build clean

swagger:
	swag init -g cmd/api/main.go -o docs

run:
	go run cmd/api/main.go

build:
	go build -o bin/auth-service cmd/api/main.go

clean:
	rm -rf bin/ docs/

deps:
	go mod download
	go install github.com/swaggo/swag/cmd/swag@latest

tidy:
	go mod tidy
