# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/baldsquad-server .

FROM alpine:3.20
# 在线代码运行器：推荐使用 Docker 沙箱模式（RUNNER_MODE=docker），
# 构建时传入 --build-arg INSTALL_DOCKER_CLI=true 安装 docker CLI，并挂载 /var/run/docker.sock。
# 本地进程模式（default）依赖容器内的运行时（node / python3 / go 等），默认镜像不包含，
# 在线运行会返回“语言不可用”；如确需在容器内直接运行，可取消下面一行注释：
# RUN apk add --no-cache nodejs python3 go
ARG INSTALL_DOCKER_CLI=false
RUN apk add --no-cache ca-certificates tzdata wget \
    && if [ "$INSTALL_DOCKER_CLI" = "true" ]; then apk add --no-cache docker-cli; fi \
    && addgroup -S baldsquad \
    && adduser -S -G baldsquad -h /app baldsquad
WORKDIR /app
COPY --from=build /out/baldsquad-server /app/baldsquad-server
COPY --chown=baldsquad:baldsquad content /app/content
RUN mkdir -p /app/data /app/uploads && chown -R baldsquad:baldsquad /app/data /app/uploads

USER baldsquad
ENV APP_ENV=production \
    PORT=18080 \
    DB_PATH=/app/data/baldsquad.db \
    CONTENT_DIR=/app/content \
    UPLOAD_DIR=/app/uploads \
    UPLOAD_MAX_MB=5 \
    LOG_LEVEL=info
EXPOSE 18080
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/health" || exit 1
ENTRYPOINT ["/app/baldsquad-server"]
