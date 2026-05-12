.PHONY: dev swagger run

swagger:
	 swag init -g cmd/api/main.go -o docs

run:
	go run cmd/api/main.go

worker:
	go run cmd/worker/main.go

dev: swagger run