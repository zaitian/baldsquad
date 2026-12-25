ARG BASE_IMAGE=eclipse-temurin:21-jdk-alpine
ARG KOTLIN_VERSION=2.0.21
FROM ${BASE_IMAGE}
ARG KOTLIN_VERSION
ARG KOTLIN_DOWNLOAD_URL=""
RUN apk add --no-cache bash curl ca-certificates unzip \
    && URL="${KOTLIN_DOWNLOAD_URL:-https://github.com/JetBrains/kotlin/releases/download/v${KOTLIN_VERSION}/kotlin-compiler-${KOTLIN_VERSION}.zip}" \
    && curl -fsSL -o /tmp/kotlin.zip "$URL" \
    && unzip -q /tmp/kotlin.zip -d /opt \
    && rm /tmp/kotlin.zip \
    && ln -s /opt/kotlinc/bin/kotlinc /usr/local/bin/kotlinc \
    && ln -s /opt/kotlinc/bin/kotlin /usr/local/bin/kotlin
ENV HOME=/tmp \
    JAVA_OPTS=-Xmx512m
USER 65534:65534
