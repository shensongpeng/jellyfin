# Jellyfin Go

A complete rewrite of the [Jellyfin](https://jellyfin.org) media server in Go.

## Building

```bash
# Build
make build

# Run in development mode
make dev

# Run tests
make test

# Cross-compile for all platforms
make build-all
```

## Docker

```bash
# Build Docker image
make docker

# Run with Docker
docker run -d \
  -p 8096:8096 \
  -v /path/to/config:/config \
  -v /path/to/cache:/cache \
  -v /path/to/media:/media \
  jellyfin-go:dev
```

## Project Structure

```
jellyfin-go/
├── cmd/jellyfin/          # Application entry point
├── internal/
│   ├── auth/              # Authentication & authorization
│   ├── config/            # Configuration loading & management
│   ├── database/          # Database layer (GORM + SQLite)
│   ├── handlers/api/      # HTTP API handlers
│   ├── middleware/        # HTTP middleware (CORS, auth, logging)
│   ├── models/
│   │   ├── dto/           # Data Transfer Objects (API responses)
│   │   └── entities/      # Domain entities (database models)
│   ├── server/            # HTTP server setup & routing
│   ├── services/
│   │   ├── library/       # Media library scanning & querying
│   │   ├── media/         # Media analysis & transcoding
│   │   ├── session/       # Active session management
│   │   └── users/         # User management
│   └── streaming/         # Media streaming (HLS, direct play)
├── pkg/
│   ├── logger/            # Structured logging (zerolog)
│   ├── crypto/            # Cryptographic utilities
│   ├── fileutil/          # File system helpers
│   └── httputil/          # HTTP helpers
├── Dockerfile
├── Makefile
└── go.mod
```

## Configuration

Configuration is stored in `config.yaml` within the data directory. Command-line flags override config file values:

```
--config     Path to config file
--datadir    Data directory
--logdir     Log directory  
--cachedir   Cache directory
--webdir     Web client directory
--port       HTTP port
```

## API Compatibility

This implementation aims to maintain compatibility with the Jellyfin API, supporting existing clients (Jellyfin Media Player, Android, iOS, etc.).

## Dependencies

- **Gin** - HTTP framework
- **GORM** - ORM (SQLite backend)
- **zerolog** - Structured logging
- **FFmpeg** - Media transcoding (external)

## Status

This is a work-in-progress rewrite. Implemented features:

- [x] Server startup & configuration
- [x] User management & authentication
- [x] Library scanning (file system)
- [x] Item querying with filters
- [x] Session management
- [x] Media streaming (direct play & transcode)
- [x] HLS playlist generation
- [ ] Full metadata providers (TMDb, OMDb)
- [ ] DLNA
- [ ] Live TV
- [ ] SyncPlay
- [ ] Plugin system
- [ ] WebSocket notifications
- [ ] Trickplay generation
- [ ] Image processing/resizing
