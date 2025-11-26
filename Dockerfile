# Stage 1: Builder
# We use the official Go image to compile the source code
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the dependency files first (to cache dependencies)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
# -o main: names the binary "main"
RUN go build -o main .

# Stage 2: Runner
# We use a tiny Alpine Linux image for the final container
FROM alpine:latest

# Install necessary certificates (for HTTPS calls) and bash
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/main .

# Expose the port Gin usually runs on
EXPOSE 8080

# Command to run the executable
CMD ["./main"]