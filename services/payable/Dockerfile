FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/services/payable
COPY services/payable/go.mod services/payable/go.sum ./
RUN go mod download
COPY services/payable .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o payable-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/services/payable/payable-service .
COPY --from=builder /app/services/payable/internal/repo/schema ./migrations
COPY --from=builder /app/services/payable/config ./config
EXPOSE 8085
CMD ["./payable-service"]
