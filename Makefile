.PHONY: run build swagger docker-up

run:
	go run ./cmd/server

build:
	go build -o server ./cmd/server

swagger:
	swag init -g cmd/server/main.go

docker-up:
	docker-compose up --build