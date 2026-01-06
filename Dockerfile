# Stage 1: Build Frontend
FROM node:20-slim AS frontend-builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

# Stage 2: Build Backend
FROM golang:1.21-alpine AS backend-builder
WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o hotzone-server main.go

# Stage 3: Final Image
FROM alpine:latest
WORKDIR /app
RUN apk --no-cache add ca-certificates

# Copy frontend assets
COPY --from=frontend-builder /app/dist ./dist

# Copy backend binary
COPY --from=backend-builder /app/server/hotzone-server .

EXPOSE 8080
CMD ["./hotzone-server"]
