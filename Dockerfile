# Use the official Golang image to create a build artifact
FROM golang:1.21-alpine AS builder

# Set destination for the final binary
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o github.com/hinha/go-scheduler .

# Final image
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/github.com/hinha/go-scheduler .

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./github.com/hinha/go-scheduler"]