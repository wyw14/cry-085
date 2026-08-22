# Deployment

Build `Dockerfile` for either amd64 or arm64 with Docker Buildx. Configure `DATABASE_URL`, run the versioned migration, and expose only the API port behind the deployment's TLS proxy.
