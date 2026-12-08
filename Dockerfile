# ============================================================
# Stage 1: Build frontend assets
# ============================================================
FROM node:24-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# ============================================================
# Stage 2: Compile Go binary (views and migrations embedded)
# ============================================================
FROM golang:1.27-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 generates a statically linked binary for running in minimal images
RUN CGO_ENABLED=0 go build -o /out/app .

# ============================================================
# Stage 3: Runtime image
# ============================================================
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=assets /app/public ./public

# Create a database directory for the SQLite bind mount.
# When running, mount your host's ./database to /app/database.
RUN mkdir -p /app/database && chown -R 1000:1000 /app/database

# Create the public storage directory for uploaded files.
RUN mkdir -p /app/storage/app/public && chown -R 1000:1000 /app/storage/app/public

# Create a storage directory and set permissions.
RUN mkdir -p storage && chown -R 1000:1000 storage

USER 1000

# Key: listen on 0.0.0.0 inside the container, otherwise it cannot be accessed from outside
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000

# Health check (Laravel Go has a built-in /up route)
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/app/app", "route:list"] || exit 1

CMD ["./app"]