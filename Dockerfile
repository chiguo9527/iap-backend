FROM golang:1.21-alpine AS builder

WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o surflare-iap-backend .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制二进制
COPY --from=builder /app/surflare-iap-backend .
COPY --from=builder /app/config.yaml .

EXPOSE 8080

CMD ["./surflare-iap-backend"]