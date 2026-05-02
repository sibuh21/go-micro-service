FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/services/auth
COPY services/auth/go.mod services/auth/go.sum ./
RUN go mod download
COPY services/auth .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o auth-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/services/auth/auth-service .
COPY --from=builder /app/services/auth/internal/repo/schema ./migrations
COPY --from=builder /app/services/auth/config ./config
EXPOSE 8081
CMD ["./auth-service"]
