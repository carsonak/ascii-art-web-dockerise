# Use the official Golang image as the base
FROM golang:1.24-alpine AS build

# Set environment variables
# ENV CGO_ENABLED=0 \
#     GOOS=linux \
#     GOARCH=amd64

# Set working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files for dependency installation
COPY go.mod .

# Download dependencies
RUN go mod download

# Copy the entire application source
COPY . .

# Build the Go binary
RUN go build -o server main.go

# Final lightweight stage
FROM alpine:latest

LABEL maintainer="ascii-art-web-dockerize Project"
LABEL project="ascii-art-web-dockerize"
LABEL description="Go web server that generates ASCII art and is containerized using Docker"
LABEL version="1.0"

WORKDIR /app
# Copy the compiled binary from the builder stage
COPY --from=build /app/server .
#copy frontend files
COPY ./templates ./templates
#Copy banners
COPY ./banners ./banners

# Expose the application's port
EXPOSE 8080

# Run the application
CMD ["./server"]