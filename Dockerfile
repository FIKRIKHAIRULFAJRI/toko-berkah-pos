# Stage 1: Build Vue 3 + Vite frontend
FROM node:24-alpine AS frontend-builder
WORKDIR /src/frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

# Stage 2: Build Go backend binary
FROM golang:1.27-alpine AS backend-builder
WORKDIR /src/backend

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Stage 3: Minimal production runtime (serves API + SPA on one HTTPS origin)
FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
WORKDIR /app

COPY --from=backend-builder /out/server /app/server
COPY --from=frontend-builder /src/frontend/dist /app/static

ENV STATIC_DIR=/app/static
ENV TRUST_PROXY=true
ENV STORE_TIMEZONE=Asia/Jakarta

USER app
EXPOSE 10000
ENTRYPOINT ["/app/server"]
