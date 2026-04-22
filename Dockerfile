# Build stage
FROM golang:1.25-alpine AS builder

# Install git for downloading dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application based on the SERVICE_NAME argument
ARG SERVICE_NAME
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/${SERVICE_NAME}/main.go

# Final stage
FROM alpine:latest  

# Install tzdata and ca-certificates
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Expose port (will be overridden by compose/environment if needed, exposing standard ports for documentation)
EXPOSE 8000 8081 8082 8084 50051 50052

# Command to run the executable
CMD ["./main"]
