# Stage 1: Build frontend
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy package files
COPY frontend/package*.json ./

# Install dependencies
RUN npm ci

# Copy frontend source
COPY frontend/ ./

# Build frontend
RUN npm run build

# Stage 2: Build backend
FROM golang:1.23-alpine AS backend-builder

WORKDIR /app/backend

# Install git (needed for some Go dependencies)
RUN apk add --no-cache git

# Copy go mod files
COPY backend/go.mod backend/go.sum ./

# Download dependencies (use GOTOOLCHAIN=auto to allow Go to download required version)
ENV GOTOOLCHAIN=auto
RUN go mod download

# Copy backend source
COPY backend/ ./

# Build backend binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server main.go

# Stage 3: Runtime
FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app

# Copy frontend build output
COPY --from=frontend-builder /app/frontend/dist ./static

# Copy backend binary
COPY --from=backend-builder /app/backend/server ./server

# Expose port
EXPOSE 8080

# Set environment variable for static directory
ENV STATIC_DIR=/app/static

# Run the server
ENTRYPOINT ["./server"]

