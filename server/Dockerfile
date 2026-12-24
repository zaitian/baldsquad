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
# 在线代码运行器依赖容器内的运行时（node / python3 / go）。
# 默认镜像不包含这些运行时，在线运行会返回“语言不可用”；
# 如确需在容器内开启，可取消下面一行注释（镜像体积会明显增大，公网环境建议使用 M4 的沙箱方案）：
# RUN apk add --no-cache nodejs python3 go
RUN apk add --no-cache ca-certificates tzdata wget \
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
