FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/gateway
COPY gateway/go.mod gateway/go.sum ./
RUN go mod download
COPY gateway .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway-bin main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/gateway/gateway-bin ./gateway
COPY --from=builder /app/gateway/config ./config
EXPOSE 8080
CMD ["./gateway"]
