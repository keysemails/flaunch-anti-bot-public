# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS builder

LABEL 	org.opencontainers.image.source=https://github.com/flayerlabs/flaunch-anti-bot
LABEL 	org.opencontainers.image.description="flaunch-anti-bot"

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

RUN apk --no-cache add git ca-certificates make tzdata

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download
RUN go mod verify

COPY . .

RUN make build-cross

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata wget

COPY --from=builder /build/bin/flaunch-anti-bot-linux-amd64 /usr/local/bin/flaunch-anti-bot

RUN adduser -D -g '' appuser
USER appuser

EXPOSE 8080 6060

# Health check - using metrics endpoint
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/livez || exit 1

ENTRYPOINT ["/usr/local/bin/flaunch-anti-bot"] 