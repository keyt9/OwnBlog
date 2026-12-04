# 多阶段构建：编译阶段有 Go 工具链，运行阶段只要一个二进制。
# 不用 distroless 是因为本机拉 gcr.io 不稳，alpine 更省事；体积差 5MB 左右。

FROM golang:1.27.2-alpine AS build
WORKDIR /src

# GOTOOLCHAIN=local：镜像里的 Go 必须直接满足 go.mod 的 toolchain 要求，
# 不满足就构建失败——而不是悄悄去网上下一个工具链（离线环境会卡很久）。
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOTOOLCHAIN=local \
    GOPROXY=https://goproxy.cn,direct

# 先只拷依赖清单，改动代码时这层缓存不会失效
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build /src/config.yaml /app/config.yaml

USER appuser
EXPOSE 8080

# 容器里没有 shell 便捷命令，健康检查交给 compose 用 wget 打 /healthz
ENTRYPOINT ["/app/server"]
