################
# BUILD BINARY #
################
FROM golang:1.24-alpine AS builder

ENV TZ=Asia/Jakarta
RUN apk add --no-cache ca-certificates git openssh-client bash jq curl tzdata build-base \
  && update-ca-certificates

WORKDIR /app

# Ambil modul dulu untuk cache layer
COPY go.mod go.sum ./
# BuildKit cache untuk go mod
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source belakangan biar cache ke-reuse
COPY . .

# Install swaggo CLI
#RUN go install github.com/swaggo/swag/v2/cmd/swag@latest

# Generate docs (pastikan path main sesuai proyekmu)
#RUN swag init -g cmd/server/main.go -o docs --parseDependency

# Build: sematkan metadata via ldflags (ARG biar bisa diisi dari workflow)
ARG APP_VERSION=dev
ARG APP_ENV=dev
ARG GIT_SHA=unknown
ARG BUILT_AT=unknown

# BuildKit cache untuk kompilasi
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -tags "netgo osusergo timetzdata" \
      -ldflags "-s -w \
        -X 'main.Version=${APP_VERSION}' \
        -X 'main.Env=${APP_ENV}' \
        -X 'main.Commit=${GIT_SHA}' \
        -X 'main.BuiltAt=${BUILT_AT}'" \
      -o /out/app ./cmd/api/main.go


#####################
# MAKE SMALL BINARY #
#####################
FROM alpine:latest

ENV TZ=Asia/Jakarta
RUN apk add --no-cache ca-certificates tzdata bash busybox-extras \
  && update-ca-certificates \
  && ln -snf "/usr/share/zoneinfo/$TZ" /etc/localtime \
  && echo "$TZ" > /etc/timezone

# Non-root user
RUN addgroup -S scheduler-admin && adduser -S scheduler-admin -G scheduler-admin

WORKDIR /app

# Salin artefak yang dibutuhkan saja
COPY --from=builder /out/go-scheduler /app/go-scheduler
COPY --from=builder /app/docs /app/docs
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Struktur kerja & izin
RUN mkdir -p /app/logs && chown -R scheduler-admin:scheduler-admin /app
USER scheduler-admin

EXPOSE 8080
ENTRYPOINT ["/app/go-scheduler"]
