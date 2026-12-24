ARG BASE_IMAGE=golang:1.26-alpine
FROM ${BASE_IMAGE}
# 预先编译标准库并固化只读构建缓存，避免每次在线运行都重新编译 stdlib（约 170MB 镜像增量）。
RUN mkdir -p /opt/gocache && GOCACHE=/opt/gocache go build std && chmod -R a+rX /opt/gocache
ENV HOME=/tmp \
    GOCACHE=/opt/gocache \
    GOPATH=/tmp/gopath \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0
USER 65534:65534
