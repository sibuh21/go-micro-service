FROM golang:alpine AS builder
WORKDIR /app

# Copy shared library
COPY pkg /app/pkg

# Copy service files
WORKDIR /app/services/contact
COPY services/contact/go.mod services/contact/go.sum ./
RUN go mod download
COPY services/contact .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o contact-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/services/contact/contact-service .
COPY --from=builder /app/services/contact/internal/repo/schema ./migrations
COPY --from=builder /app/services/contact/config ./config
EXPOSE 8082
CMD ["./contact-service"]
