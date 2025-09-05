# Docker Deployment Guide

This guide covers different Docker deployment options for the Salary Advance Loan Service, optimized for minimal image size and production readiness.

## 🐳 Docker Variants

### 1. Scratch-based (Ultra-minimal)
- **File**: `Dockerfile`
- **Base**: `scratch`
- **Size**: ~5-10MB
- **Use case**: Production, maximum security
- **Features**: Static binary, no shell, minimal attack surface

### 2. Distroless (Balanced)
- **File**: `Dockerfile.distroless`
- **Base**: `gcr.io/distroless/static-debian11:nonroot`
- **Size**: ~10-15MB
- **Use case**: Production with some debugging capabilities
- **Features**: Non-root user, CA certificates, timezone data

### 3. Multi-architecture
- **File**: `Dockerfile.multiarch`
- **Base**: `scratch`
- **Size**: ~5-10MB per architecture
- **Use case**: Cross-platform deployment
- **Features**: Supports AMD64 and ARM64

## 🚀 Quick Start

### Build and Run (Scratch)
```bash
# Build the image
docker build -t salary-advance-loan-service .

# Run the container
docker run -p 8080:8080 \
  -e DATABASE_URL="postgres://user:pass@host:5432/db" \
  -e JWT_SECRET="your-secret-key" \
  salary-advance-loan-service
```

### Build and Run (Distroless)
```bash
# Build the image
docker build -f Dockerfile.distroless -t salary-advance-loan-service .

# Run the container
docker run -p 8080:8080 \
  -e DATABASE_URL="postgres://user:pass@host:5432/db" \
  -e JWT_SECRET="your-secret-key" \
  salary-advance-loan-service
```

### Using Build Script
```bash
# Make script executable
chmod +x build-docker.sh

# Build with default settings (scratch)
./build-docker.sh

# Build distroless variant
./build-docker.sh -v distroless -t v1.0.0

# Build multi-architecture
./build-docker.sh -v multiarch -t latest
```

## 🏗️ Development with Docker Compose

### Development Environment
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f salary-advance-service

# Stop services
docker-compose down
```

### Production Environment
```bash
# Create environment file
cat > .env << EOF
DATABASE_URL=postgres://user:pass@host:5432/db
JWT_SECRET=your-super-secret-key
POSTGRES_PASSWORD=secure-password
EOF

# Start production services
docker-compose -f docker-compose.prod.yml up -d
```

## 📊 Image Size Comparison

| Variant | Base Image | Approx Size | Features |
|---------|------------|-------------|----------|
| Scratch | `scratch` | ~5-10MB | Ultra-minimal, static binary |
| Distroless | `distroless/static` | ~10-15MB | Non-root, CA certs, timezone |
| Alpine | `alpine:latest` | ~20-30MB | Shell access, package manager |
| Ubuntu | `ubuntu:20.04` | ~50-100MB | Full OS, debugging tools |

## 🔧 Optimization Features

### Build Optimizations
- **Multi-stage build**: Separate build and runtime environments
- **Static linking**: No external dependencies
- **Stripped binaries**: Removed debug symbols (`-s -w` flags)
- **Trimmed paths**: Removed build paths from binary
- **Layer caching**: Optimized COPY order for better caching

### Runtime Optimizations
- **Non-root user**: Enhanced security
- **Health checks**: Container health monitoring
- **Resource limits**: CPU and memory constraints
- **Log rotation**: Prevents disk space issues
- **Graceful shutdown**: Proper signal handling

## 🛡️ Security Features

### Scratch Image Security
- **No shell**: Cannot execute arbitrary commands
- **No package manager**: No attack surface from package vulnerabilities
- **Minimal filesystem**: Only essential files present
- **Static binary**: No dynamic linking vulnerabilities

### Distroless Image Security
- **Non-root user**: Runs as non-privileged user
- **Minimal base**: Only essential runtime components
- **No shell**: Limited attack surface
- **CA certificates**: Secure HTTPS communication

## 📝 Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DATABASE_URL` | PostgreSQL connection string | - | Yes |
| `JWT_SECRET` | JWT signing secret | - | Yes |
| `PORT` | Server port | 8080 | No |
| `ENV` | Environment (dev/prod) | dev | No |

## 🔍 Troubleshooting

### Common Issues

#### 1. Container Won't Start
```bash
# Check logs
docker logs salary-advance-service

# Check if port is available
netstat -tulpn | grep 8080
```

#### 2. Database Connection Issues
```bash
# Test database connection
docker exec -it salary-advance-postgres psql -U postgres -d salary_advance_db

# Check environment variables
docker exec -it salary-advance-service env | grep DATABASE
```

#### 3. Permission Issues
```bash
# Check file permissions
docker exec -it salary-advance-service ls -la /

# Run as root for debugging (not recommended for production)
docker run --user root -it salary-advance-service sh
```

### Debugging Commands

```bash
# Inspect image layers
docker history salary-advance-loan-service

# Check image size
docker images salary-advance-loan-service

# Analyze image contents
docker run --rm -it salary-advance-loan-service ls -la /

# Check running processes
docker exec -it salary-advance-service ps aux
```

## 🚀 Production Deployment

### 1. Build Production Image
```bash
# Build with production optimizations
docker build -f Dockerfile.distroless -t salary-advance-loan-service:prod .
```

### 2. Deploy with Docker Compose
```bash
# Create production environment file
cat > .env.prod << EOF
DATABASE_URL=postgres://prod_user:secure_password@prod_host:5432/salary_advance_db
JWT_SECRET=super-secure-jwt-secret-key
POSTGRES_PASSWORD=secure_database_password
EOF

# Deploy production stack
docker-compose -f docker-compose.prod.yml --env-file .env.prod up -d
```

### 3. Monitor and Maintain
```bash
# Check service health
docker-compose -f docker-compose.prod.yml ps

# View logs
docker-compose -f docker-compose.prod.yml logs -f

# Update service
docker-compose -f docker-compose.prod.yml pull
docker-compose -f docker-compose.prod.yml up -d
```

## 📈 Performance Tuning

### Resource Limits
```yaml
deploy:
  resources:
    limits:
      cpus: '1.0'
      memory: 512M
    reservations:
      cpus: '0.5'
      memory: 256M
```

### Health Check Configuration
```yaml
healthcheck:
  test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 40s
```

## 🔄 CI/CD Integration

### GitHub Actions Example
```yaml
name: Build and Push Docker Image

on:
  push:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Build Docker image
        run: |
          docker build -t salary-advance-loan-service:${{ github.sha }} .
          docker build -f Dockerfile.distroless -t salary-advance-loan-service:distroless-${{ github.sha }} .
      - name: Push to registry
        run: |
          echo ${{ secrets.DOCKER_PASSWORD }} | docker login -u ${{ secrets.DOCKER_USERNAME }} --password-stdin
          docker push salary-advance-loan-service:${{ github.sha }}
```

This Docker setup provides multiple deployment options optimized for different use cases, from development to production, with a focus on minimal image size and security.
