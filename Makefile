include .env
export

.PHONY: backend-fmt, backend-vet, backend-build, backend-run

backend-fmt:
	go -C backend fmt ./...

backend-vet: backend-fmt
	go vet ./backend/...

backend-build: backend-vet
	go build -o gathering ./backend/api

backend-run: backend-vet
	go run ./backend/api
	
