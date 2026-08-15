include .env

.PHONY: bash deps run test build build-linux build-windows

up:
	@docker compose up -d

stop:
	@docker compose down

bash:
	@docker compose exec $(APP_NAME) bash

# Đồng bộ dependency và tạo/cập nhật go.sum trong source bind mount.
deps:
	@docker compose exec $(APP_NAME) go mod tidy

run: deps
	@docker compose exec $(APP_NAME) go run .

test: deps
	@docker compose exec $(APP_NAME) go test ./...

build: build-linux build-windows

build-linux: deps
	@docker compose exec \
		-e CGO_ENABLED=1 \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		$(APP_NAME) go build -trimpath -ldflags="-s -w" \
		-o bin/$(APP_NAME)-linux-amd64-v$(VERSION) .

build-windows: deps
	@docker compose exec \
		-e CGO_ENABLED=1 \
		-e CC=x86_64-w64-mingw32-gcc \
		-e GOOS=windows \
		-e GOARCH=amd64 \
		$(APP_NAME) go build -trimpath -ldflags="-H windowsgui -s -w" \
		-o bin/$(APP_NAME)-windows-amd64-v$(VERSION).exe .
