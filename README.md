# Ericsson S3 Proxy Microservice

This microservice provides S3 capabilities to cloud-native Ericsson products. It acts as a lightweight proxy/gateway to S3-compatible storage.

## Features

- **Object Management**: Upload, retrieve, and list objects in an S3 bucket.
- **Configurable**: Easily configured via environment variables.
- **Cloud-Native**: Ready for Kubernetes deployment with Helm charts and Docker.
- **Structured Logging**: Uses `uber-go/zap` for high-performance structured logging.
- **Graceful Shutdown**: Handles SIGINT and SIGTERM for clean exits.

## Getting Started

### Prerequisites

- Go 1.21+
- Docker
- Helm (for K8s deployment)

### Local Development

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/ericsson/s3-proxy
    cd s3-proxy
    ```

2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Run the service**:
    ```bash
    export S3_BUCKET=my-bucket
    export S3_REGION=us-east-1
    export S3_ACCESS_KEY=your-access-key
    export S3_SECRET_KEY=your-secret-key
    go run cmd/proxy/main.go
    ```

### Running with Docker

```bash
make docker-build
docker run -p 8080:8080 -e S3_BUCKET=... ericsson/s3-proxy
```

### Deploying to Kubernetes

```bash
make deploy-local
```

## API Documentation

- `GET /health`: Health check endpoint.
- `GET /api/v1/objects`: List all objects in the configured bucket.
- `GET /api/v1/objects/:key`: Download an object by its key.
- `POST /api/v1/objects/:key`: Upload an object.

## Testing

Run tests with:
```bash
make test
```
