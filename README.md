# GoBlog - High-Performance Blog CMS

A production-ready, high-performance blog content management system built with Go and PostgreSQL, optimized for speed, scalability, and security.

## Features

### Core Features
- 🚀 **High Performance**: Built with Go for blazing fast response times
- 💾 **PostgreSQL**: Advanced database with full-text search and indexing
- ⚡ **Redis Caching**: Intelligent caching for frequently accessed content
- 🔒 **Secure Authentication**: bcrypt password hashing and secure session management
- 🎨 **Clean UI**: Modern, responsive design for both public and admin interfaces
- 📝 **Rich Content**: Support for posts, pages, categories, and tags
- 🔍 **Full-Text Search**: PostgreSQL-powered search with ranking
- 👥 **Role-Based Access**: Admin, Editor, and Author roles with different permissions

### Technical Features
- Connection pooling with pgxpool (5-25 concurrent connections)
- Rate limiting to prevent API abuse
- GZIP compression for all HTTP responses
- Graceful shutdown handling
- Health check endpoint
- Database migration support
- Docker and Docker Compose  ready
- Comprehensive error handling and logging

## Tech Stack

- **Backend**: Go 1.21+
- **Database**: PostgreSQL 15+
- **Cache**: Redis 7+
- **Router**: Chi (lightweight and fast)
- **Driver**: pgx/v5 (fastest PostgreSQL driver for Go)
- **Authentication**: Native Go with bcrypt
- **Templating**: Go html/template

## Project Structure

```
goblog/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── models/                  # Data models
│   ├── database/                # Database connection and migrations
│   ├── cache/                   # Redis cache layer
│   ├── handlers/                # HTTP handlers
│   ├── middleware/              # HTTP middleware
│   ├── services/                # Business logic
│   └── utils/                   # Utility functions
├── migrations/                  # SQL migration files
├── web/
│   ├── templates/               # HTML templates
│   └── static/                  # CSS, JS, images
├── .env.example                 # Environment variables template
├── Dockerfile                   # Docker configuration
├── docker-compose.yml           # Docker Compose setup
├── Makefile                     # Build and run commands
└── README.md                    # This file
```

## Installation

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Redis 7 or higher
- Make (optional, for convenience)

### Quick Start

1. **Clone the repository**
   ```bash
   cd /Users/lakshya/cold-storage-management-system/goblog
   ```

2. **Copy environment configuration**
   ```bash
   cp .env.example .env
   ```
   
3. **Edit .env with your settings**
   ```bash
   # Update these values in .env:
   DB_PASSWORD=your_secure_password
   SESSION_SECRET=generate-a-secure-random-key-at-least-32-characters
   ```

4. **Install dependencies**
   ```bash
   go mod download
   ```

5. **Setup PostgreSQL database**
   ```bash
   # Create database
   createdb goblog
   
   # Run migrations
   psql -d goblog -f migrations/001_initial.sql
   
   # Load sample data (optional)
   psql -d goblog -f migrations/sample_data.sql
   ```

6. **Start Redis**
   ```bash
   redis-server
   ```

7. **Run the application**
   ```bash
   go run cmd/server/main.go
   # Or with Make:
   make run
   ```

8. **Access the application**
   - Public site: http://localhost:8080
   - Admin panel: http://localhost:8080/admin/login
   - Health check: http://localhost:8080/health

### Default Credentials

```
Username: admin
Password: admin123
```

**⚠️ Change the default password immediately after first login!**

## Using Docker

### Docker Compose (Recommended)

1. **Start all services**
   ```bash
   docker-compose up -d
   ```

2. **View logs**
   ```bash
   docker-compose logs -f app
   ```

3. **Stop services**
   ```bash
   docker-compose down
   ```

### Manual Docker Build

```bash
docker build -t goblog .
docker run -p 8080:8080 --env-file .env goblog
```

## Configuration

### Environment Variables

All configuration is done through environment variables. See `.env.example` for all available options:

#### Database Settings
- `DB_HOST`: PostgreSQL host (default: localhost)
- `DB_PORT`: PostgreSQL port (default: 5432)
- `DB_USER`: Database user
- `DB_PASSWORD`: Database password (required)
- `DB_NAME`: Database name (default: goblog)
- `DB_MAX_CONNS`: Maximum connections in pool (default: 25)
- `DB_MIN_CONNS`: Minimum connections in pool (default: 5)

#### Redis Settings
- `REDIS_ADDR`: Redis address (default: localhost:6379)
- `REDIS_PASSWORD`: Redis password (optional)

#### Server Settings
- `SERVER_PORT`: HTTP server port (default: 8080)
- `SERVER_READ_TIMEOUT`: Read timeout (default: 10s)
- `SERVER_WRITE_TIMEOUT`: Write timeout (default: 10s)

#### Security Settings
- `SESSION_SECRET`: Secret key for sessions (required, min 32 chars)
- `BCRYPT_COST`: Password hashing cost (default: 12)
- `SESSION_DURATION`: Session validity duration (default: 24h)

#### Performance Settings
- `CACHE_DURATION`: Cache TTL (default: 300s)
- `ENABLE_GZIP`: Enable GZIP compression (default: true)
- `MAX_UPLOAD_SIZE`: Max file upload size in bytes (default: 10MB)

#### Rate Limiting
- `RATE_LIMIT_REQUESTS`: Max requests per window (default: 100)
- `RATE_LIMIT_WINDOW`: Time window (default: 1m)

## Usage

### Admin Panel

Access the admin panel at `/admin/login` and use the default credentials or create a new admin user.

#### Dashboard
- View statistics (total posts, users, etc.)
- Quick actions for creating posts and pages

#### Managing Posts
1. Navigate to "Posts" in the admin sidebar
2. Click "Create New Post" to add a post
3. Fill in title, content, excerpt
4. Assign categories and tags
5. Upload a featured image
6. Set SEO meta title and description
7. Choose status (Draft/Published)
8. Click "Save" or "Publish"

#### Managing Users
(Admin only)
1. Navigate to "Users"
2. View all users and their roles
3. Create new users with specific roles
4. Edit or delete existing users

### Public Site

- **Homepage**: Latest published posts with pagination
- **Post View**: Full post with author info, categories, tags
- **Search**: Full-text search across all posts
- **Categories/Tags**: Browse posts by category or tag

## API Endpoints

### Public Routes
- `GET /` - Homepage
- `GET /post/{slug}` - View single post
- `GET /search?q=query` - Search posts
- `GET /health` - Health check

### Admin Routes (Authentication Required)
- `GET /admin` - Dashboard
- `GET /admin/login` - Login page
- `POST /admin/login` - Login handler
- `GET /admin/logout` - Logout

## Development

### Running Tests
```bash
go test ./...
# Or with Make:
make test
```

### Code Formatting
```bash
go fmt ./...
# Or with Make:
make fmt
```

### Building for Production
```bash
go build -o goblog cmd/server/main.go
# Or with Make:
make build
```

## Performance Benchmarks

Expected performance metrics:
- Homepage load: < 100ms (with cache)
- Post view: < 150ms (with cache)
- Search results: < 200ms
- Database queries: < 50ms (average)
- Cache hit rate: > 80%
- Supports 1000+ concurrent users

## Security Features

✅ bcrypt password hashing (cost 12)  
✅ Secure session management with HttpOnly cookies  
✅ CSRF protection  
✅ SQL injection prevention (parameterized queries)  
✅ XSS prevention (HTML escaping)  
✅ Rate limiting  
✅ Role-based access control  
✅ Input validation  

## Deployment

### Production Checklist

- [ ] Set strong `SESSION_SECRET` (at least 32 characters)
- [ ] Change default admin password
- [ ] Set `DB_PASSWORD` to a strong password
- [ ] Enable SSL for PostgreSQL (`DB_SSLMODE=require`)
- [ ] Use HTTPS in production
- [ ] Set up backups for PostgreSQL
- [ ] Configure Redis persistence
- [ ] Set up monitoring and logging
- [ ] Review and adjust connection pool sizes
- [ ] Configure rate limits based on traffic

### Deployment Options

1. **Docker Compose**: Use the provided `docker-compose.yml`
2. **Kubernetes**: Create deployment manifests
3. **Traditional Server**: Use systemd service
4. **Cloud Platforms**: Deploy to AWS, GCP, Azure, etc.

## Troubleshooting

### Database Connection Issues
```bash
# Check if PostgreSQL is running
pg_isready -h localhost -p 5432

# Test connection
psql -h localhost -U postgres -d goblog
```

### Redis Connection Issues
```bash
# Check if Redis is running
redis-cli ping

# Should return: PONG
```

### Port Already in Use
```bash
# Change SERVER_PORT in .env to a different port
SERVER_PORT=3000
```

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Write tests
5. Submit a pull request

## License

MIT License - feel free to use this project for any purpose.

## Support

For issues, questions, or contributions, please open an issue on GitHub.

---

Built with ❤️ using Go and PostgreSQL
