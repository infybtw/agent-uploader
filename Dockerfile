# Stage 1: Build Vue frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci || npm install
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Go + Fiber backend
FROM golang:1.24-alpine AS backend-builder
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/agent-uploader .

# Stage 3: Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY --from=backend-builder /out/agent-uploader /app/agent-uploader
COPY --from=frontend-builder /src/frontend/dist /app/web

RUN mkdir -p /data

ENV PORT=8080 \
    DATA_DIR=/data \
    WEB_DIR=/app/web \
    MAX_UPLOAD_MB=512

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:${PORT}/api/health || exit 1

ENTRYPOINT ["/app/agent-uploader"]
