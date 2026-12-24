# Both build stages run on the builder's own platform, and Go cross-compiles
# for the target, so a multi-platform build needs no emulation.
FROM --platform=$BUILDPLATFORM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
# The version this image was built as, shown in the application's footer.
ARG VERSION=dev
WORKDIR /app
RUN mkdir -p /data /authelia storage/app/public storage/app/private storage/framework/sessions storage/logs
COPY --from=build /out/app ./app
COPY --from=assets /src/public ./public
COPY docker/entrypoint.sh /entrypoint.sh

# Runs as root so the files it writes can keep the owner Authelia reads them as.
ENV APP_NAME="Authelia Admin" \
    APP_VERSION=$VERSION \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr \
    DATABASE_URL=sqlite:///data/database.sqlite \
    SESSION_DRIVER=database \
    CACHE_STORE=database \
    QUEUE_CONNECTION=sync \
    AUTHELIA_CONFIG_DIR=/authelia \
    AUTHELIA_INTERNAL_CONFIG_DIR=/config \
    AUTHELIA_URL=http://authelia:9091

VOLUME /data
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s CMD wget -qO /dev/null http://127.0.0.1:8000/up || exit 1

ENTRYPOINT ["/entrypoint.sh"]
