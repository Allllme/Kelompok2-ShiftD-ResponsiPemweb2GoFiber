# Tahap 1: build frontend
FROM node:22-alpine AS web
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Tahap 2: build backend Go
FROM golang:alpine AS api
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/api ./cmd/api

# Tahap 3: image akhir yang kecil
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=api /out/api ./api
COPY --from=web /app/frontend/dist ./frontend/dist
ENV FRONTEND_DIR=/app/frontend/dist
CMD ["./api"]