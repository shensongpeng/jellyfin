# Build stage
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -ldflags "-s -w -X main.version=$(cat VERSION 2>/dev/null || echo dev)" -o jellyfin ./cmd/jellyfin/

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache \
    ffmpeg \
    ca-certificates \
    tzdata \
    sqlite-libs \
    && adduser -D -h /jellyfin jellyfin

WORKDIR /jellyfin

COPY --from=builder /build/jellyfin /usr/local/bin/jellyfin

# Default directories
RUN mkdir -p /config /cache /media && \
    chown -R jellyfin:jellyfin /config /cache /media /jellyfin

USER jellyfin

EXPOSE 8096 8920

VOLUME ["/config", "/cache", "/media"]

ENTRYPOINT ["jellyfin"]
CMD ["--datadir", "/config", "--cachedir", "/cache"]
