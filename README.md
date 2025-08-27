# Cupertino Package Registry

Package registry server for the Cupertino package manager. Provides REST API and web interface for package management.

## Installation

```bash
git clone <repository>
cd cupertino-registry
go mod download
```

## Usage

### Local Development
```bash
go run .
```

### Docker
```bash
docker-compose up -d
```

### Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `BASE_URL` | `http://localhost:8080` | Public base URL |
| `DATABASE_FILE` | `./registry.db` | SQLite database path |
| `PACKAGES_DIR` | `./packages` | Package storage directory |
| `ADMIN_API_KEY` | _(empty)_ | Admin API key |
| `ENABLE_CORS` | `true` | Enable CORS |
| `MAX_UPLOAD_SIZE` | `100MB` | Maximum upload size |

## API Reference

### Endpoints

**Public:**
- `GET /api/packages` - List packages
- `GET /api/packages/{name}` - Get package info
- `GET /api/packages/{name}/{version}` - Get version details
- `GET /api/search?q={query}` - Search packages
- `GET /api/stats` - Statistics
- `GET /packages/{name}-{version}.tar.gz` - Download package
- `GET /health` - Health check

**Admin (requires API key):**
- `POST /api/packages` - Upload package
- `PUT /api/packages/{name}` - Update package
- `DELETE /api/packages/{name}` - Delete package

### Authentication

Include API key in header:
```bash
curl -H "X-API-Key: your-key" ...
```

### Package Upload

```bash
curl -X POST http://localhost:8080/api/packages \
  -H "X-API-Key: your-key" \
  -F "metadata={\"name\":\"pkg\",\"version\":\"1.0.0\",\"description\":\"Package\",\"files\":{\"bin/tool\":\"/usr/local/bin/tool\"}}" \
  -F "file=@pkg-1.0.0.tar.gz"
```

### Package Schema

```json
{
  "name": "package-name",
  "version": "1.0.0",
  "description": "Package description",
  "homepage": "https://example.com",
  "license": "MIT",
  "dependencies": {"git": ">=2.0.0"},
  "files": {"bin/tool": "/usr/local/bin/tool"}
}
```

## Deployment

### Security

- Set strong `ADMIN_API_KEY`
- Use HTTPS in production
- Restrict admin endpoints
- Regular backups
- Monitor disk space

### Monitoring

Health check:
```bash
curl http://localhost:8080/health
```

Backup:
```bash
tar -czf backup.tar.gz registry.db packages/
```

### Reverse Proxy

```nginx
server {
    listen 80;
    server_name registry.example.com;
    
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    
    client_max_body_size 100M;
}
```

## Build

```bash
# Local
go build -o registry .

# Linux
CGO_ENABLED=1 GOOS=linux go build -o registry-linux .

# Docker
docker build -t cupertino-registry .
```

## Architecture

```
cupertino-registry/
├── main.go           # Server entry
├── models.go         # Data structures
├── database.go       # SQLite operations
├── handlers.go       # HTTP handlers
├── auth.go          # Authentication
├── templates/       # HTML templates
├── static/          # CSS/JS
├── Dockerfile
└── docker-compose.yml
```