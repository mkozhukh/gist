# Gist

A simple web service for publishing markdown content with syntax highlighting.

## Features

- 📝 **Publish markdown content** - POST markdown content and get a shareable URL
- 🔗 **Short URLs** - Generated 8-character unique identifiers using nanoid
- 🎨 **Syntax highlighting** - Code blocks rendered with GitHub-style highlighting
- 🌐 **Dual format access** - View as HTML or raw markdown with `.md` suffix
- ⚙️ **Configuration** - TOML config files with environment variable overrides
- 🗄️ **SQLite storage** - Lightweight database with automatic migrations
- 🐳 **Docker ready** - Minimal Alpine-based Docker image with Traefik support

## Quick Start

### Local Development

1. **Build the application:**
   ```bash
   go build -o gist ./cmd/server
   ```

2. **Run the server:**
   ```bash
   ./gist
   ```

3. **Create a gist:**
   ```bash
   curl -X POST http://localhost:8080 \
     -H "Content-Type: text/plain" \
     -d "# Hello World

   This is a **markdown** gist with code:

   \`\`\`go
   func main() {
       fmt.Println(\"Hello, World!\")
   }
   \`\`\`"
   ```

4. **Access your gist:**
   - HTML view: `http://localhost:8080/{uid}`
   - Markdown view: `http://localhost:8080/{uid}.md`

### Docker

1. **Using Docker Compose:**
   ```bash
   docker-compose up -d
   ```

2. **Building manually:**
   ```bash
   docker build -t gist .
   docker run -p 8080:8080 -v $(pwd)/data:/root/data gist
   ```

## Configuration

### Config File (config.toml)

```toml
[server]
port = 8080
base_url = "http://localhost:8080"

[database]
path = "data/gists.db"
```

### Environment Variables

All configuration options can be overridden with environment variables using the `GIST_` prefix:

```bash
export GIST_SERVER_PORT=9000
export GIST_SERVER_BASE_URL=https://gist.example.com
export GIST_DATABASE_PATH=/data/gists.db
```

## API

### POST /

Create a new gist from markdown content.

**Request:**
```bash
curl -X POST http://localhost:8080 \
  -H "Content-Type: text/plain" \
  -d "# My Gist Content"
```

**Response:**
```json
{
  "url": "http://localhost:8080/abc12345"
}
```

### GET /{uid}

Retrieve gist as rendered HTML with syntax highlighting.

**Response:** HTML page with rendered markdown

### GET /{uid}.md

Retrieve raw markdown content.

**Response:** Plain text markdown

## Tech Stack

- **Go 1.23+** - Programming language
- **Chi** - HTTP router
- **Cobra** - CLI framework
- **SQLite** - Database with sqlx
- **Goldmark** - Markdown parser with syntax highlighting
- **Chroma** - Syntax highlighter
- **Koanf** - Configuration management
- **Nanoid** - URL-safe ID generation

## Development

### Prerequisites

- Go 1.23+
- SQLite3

### Building

```bash
go build -o gist ./cmd/server
```

### Formatting

```bash
go fmt ./...
```

### Project Structure

```
├── cmd/server/          # CLI entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection & models
│   ├── handlers/        # HTTP request handlers
│   ├── repository/      # Database operations
│   └── service/         # Business logic
├── migrations/          # SQL migration files
├── config.toml         # Default configuration
├── docker-compose.yml  # Docker Compose with Traefik
└── Dockerfile         # Multi-stage Docker build
```

## Deployment

### Traefik Integration

The included `docker-compose.yml` provides Traefik labels for automatic HTTPS:

```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.gist.rule=Host(`gist.teamlor.dev`)"
  - "traefik.http.routers.gist.entrypoints=websecure"
  - "traefik.http.routers.gist.tls.certresolver=letsencrypt"
```

### Production Setup

1. Create external Traefik network:
   ```bash
   docker network create traefik
   ```

2. Update domain in `docker-compose.yml`

3. Deploy:
   ```bash
   docker-compose up -d
   ```

## License

MIT License - see [LICENSE](LICENSE) file.

## Author

Maksim Kozhukh, 2025