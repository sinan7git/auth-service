# Authentication Microservice

Production-ready authentication service built with Golang and Kubernetes.

## Features
- User registration and login
- JWT-based authentication
- PostgreSQL database
- Kubernetes deployment with high availability
- Health check endpoints

## Tech Stack
- **Language:** Go 1.24
- **Framework:** Gin
- **Database:** PostgreSQL 15
- **Authentication:** JWT (golang-jwt/jwt)
- **Container:** Docker (multi-stage builds)
- **Orchestration:** Kubernetes

## Local Development
```bash
# Start database
docker run --name postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:15

# Run application
go run cmd/api/main.go
```

## Kubernetes Deployment
```bash
minikube start
minikube image load auth-service:v1
kubectl apply -f k8s/
```

## API Endpoints
- `POST /api/v1/register` - Register new user
- `POST /api/v1/login` - Login and get JWT token
- `GET /api/v1/profile` - Get user profile (protected)

## Architecture Decisions
- Multi-stage Docker builds for minimal image size
- ConfigMaps for environment configuration
- Health probes for automatic recovery
- Stateless authentication for horizontal scaling
