include .env

.PHONY: bash deps run test build build-linux build-windows build-appimage

up:
	@docker compose up -d

stop:
	@docker compose down

bash:
	@docker compose exec $(APP_NAME) bash

# Đồng bộ dependency và tạo/cập nhật go.sum trong source bind mount.
deps:
	@docker compose exec $(APP_NAME) go mod tidy

run:
	@docker compose exec $(APP_NAME) go run .

test:
	@docker compose exec $(APP_NAME) go test ./...

build: build-linux build-windows build-appimage

build-linux:
	@docker compose exec \
		-e CGO_ENABLED=1 \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		$(APP_NAME) go build -trimpath -ldflags="-s -w" \
		-o bin/$(APP_NAME)-v$(VERSION)-linux-amd64 .

build-windows:
	@docker compose exec \
		-e CGO_ENABLED=1 \
		-e CC=x86_64-w64-mingw32-gcc \
		-e GOOS=windows \
		-e GOARCH=amd64 \
		$(APP_NAME) go build -trimpath -ldflags="-H windowsgui -s -w" \
		-o bin/$(APP_NAME)-v$(VERSION)-windows-amd64.exe .

build-appimage:
	@docker compose exec -e VERSION=$(VERSION) $(APP_NAME) packaging/linux/build-appimage.sh
