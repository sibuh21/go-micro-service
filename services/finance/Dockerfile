FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/services/finance
COPY services/finance/go.mod services/finance/go.sum ./
RUN go mod download
COPY services/finance .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o finance-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/services/finance/finance-service .
COPY --from=builder /app/services/finance/internal/repo/schema ./migrations
COPY --from=builder /app/services/finance/config ./config
EXPOSE 8083
CMD ["./finance-service"]
