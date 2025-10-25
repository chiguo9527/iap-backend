.PHONY: help build run test clean docker-build docker-run docker-stop docker-logs deps

help:
	@echo "可用命令:"
	@echo "  make build        - 构建项目"
	@echo "  make run          - 运行项目"
	@echo "  make test         - 运行测试"
	@echo "  make clean        - 清理构建文件"
	@echo "  make docker-build - 构建 Docker 镜像"
	@echo "  make docker-run   - 运行 Docker Compose"
	@echo "  make docker-stop  - 停止 Docker Compose"
	@echo "  make docker-logs  - 查看日志"
	@echo "  make deps         - 安装依赖"

build:
	go build -o surflare-iap-backend main.go

run:
	go run main.go

test:
	go test ./...

clean:
	rm -f surflare-iap-backend
	go clean

docker-build:
	docker build -t surflare-iap-backend:latest .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

docker-logs:
	docker-compose logs -f backend

deps:
	go mod download
	go mod tidy