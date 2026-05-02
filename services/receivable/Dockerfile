FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/services/receivable
COPY services/receivable/go.mod services/receivable/go.sum ./
RUN go mod download
COPY services/receivable .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o receivable-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/services/receivable/receivable-service .
COPY --from=builder /app/services/receivable/internal/repo/schema ./migrations
COPY --from=builder /app/services/receivable/config ./config
EXPOSE 8084
CMD ["./receivable-service"]
