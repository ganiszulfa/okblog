# OKBlog AI Service

A Go-based microservice that provides AI summarization capabilities for the OKBlog platform.

## Features

- **Two-Level Caching Strategy**: 
  - Post content cached for 10 minutes to reduce DB load
  - Summaries cached by content hash for 1 day to handle content changes
- **Content-Based Summary Caching**: Uses SHA256 hash to detect content changes
- **DigitalOcean AI Integration**: Leverages DigitalOcean's Gradient Platform for summarization
- **MySQL Integration**: Validates post existence and retrieves content
- **RESTful API**: Clean HTTP endpoints using Gin framework
- **Docker Support**: Containerized for easy deployment

## Endpoints

### GET /api/ai/summarize

Summarizes a blog post by slug.

**Query Parameters:**
- `slug` (required): The unique slug identifier of the post

**Response:**
```json
{
  "slug": "example-post",
  "summary": "Generated summary text...",
  "cached": true,
  "post_cached": true,
  "content_hash": "a1b2c3d4e5f6..."
}
```

**Response when generating new summary:**
```json
{
  "slug": "example-post",
  "summary": "Newly generated summary...",
  "cached": false,
  "post_cached": false,
  "content_hash": "a1b2c3d4e5f6..."
}
```

### GET /health

Health check endpoint.

**Response:**
```json
{
  "status": "ok",
  "service": "okblog-ai"
}
```

## Environment Variables

### Application Configuration
- `GIN_PORT`: Port for the HTTP server (default: 3003)

### Database Configuration
- `MYSQL_HOST`: MySQL database host (default: okblog-mysql)
- `MYSQL_PORT`: MySQL database port (default: 3306)
- `MYSQL_USER`: MySQL username (default: root)
- `MYSQL_PASSWORD`: MySQL password (default: root)
- `MYSQL_DBNAME`: MySQL database name (default: okblog)
- `VALKEY_ADDR`: Valkey/Redis address (default: okblog-valkey:6379)
- `VALKEY_PASSWORD`: Valkey/Redis password (default: empty)

### DigitalOcean AI Agent Configuration
- `DO_AI_AGENT_ENDPOINT`: **Required** - Your DigitalOcean AI agent endpoint URL
- `DO_AI_AGENT_ACCESS_KEY`: **Required** - Your DigitalOcean AI agent access key
- `DO_AI_REQUEST_TIMEOUT_SECONDS`: Request timeout in seconds (default: 30)
- `DO_AI_MAX_TOKENS`: Maximum tokens to generate (default: 200)

## Development

### Prerequisites

- Go 1.24.2 or later
- Access to MySQL database with posts table
- Access to Valkey/Redis instance

### Running Locally

```bash
go mod tidy
go run main.go
```

### Setting up DigitalOcean AI Agent

1. Create an AI agent on [DigitalOcean's Gradient Platform](https://docs.digitalocean.com/products/gradient-platform/how-to/create-agents/)
2. Set the agent's endpoint to public or create an access key for private endpoints
3. Copy the agent endpoint URL and access key
4. Set the environment variables:
   ```bash
   export DO_AI_AGENT_ENDPOINT="https://your-agent-id.ondigitalocean.app"
   export DO_AI_AGENT_ACCESS_KEY="your-access-key"
   ```

### Running with Docker

```bash
docker-compose up --build
```

**Note**: Make sure to set the `DO_AI_AGENT_ENDPOINT` and `DO_AI_AGENT_ACCESS_KEY` environment variables before running docker-compose.

## Architecture

The service follows a clean architecture pattern with a two-level caching strategy:

### Flow
1. **Post Retrieval**: Check `ai:post:{slug}` cache (10min TTL) → MySQL if not cached
2. **Content Hashing**: Calculate SHA256 hash of post content
3. **Summary Lookup**: Check `ai:summary:hash:{hash}` cache (1day TTL)
4. **AI Generation**: Call DigitalOcean AI if summary not cached
5. **Response**: Return summary with cache status information

### Structure
- `main.go`: Application entry point and server setup
- `pkg/database/`: Database connection utilities with TTL support
- `pkg/handler/`: HTTP request handlers with caching logic
- `pkg/service/`: DigitalOcean AI service integration

### Cache Keys
- Post content: `ai:post:{slug}` (TTL: 10 minutes)
- Summary: `ai:summary:hash:{sha256}` (TTL: 1 day)

## Future Enhancements

This is the initial implementation. Future versions will include:
- Actual AI summarization logic
- Background processing capabilities
- Enhanced error handling and logging
- Metrics and monitoring