# Use the official Golang alpine image as the base
FROM golang:1.24-alpine AS build

# Set working directory inside the container
WORKDIR /app

# Copy the entire application source
COPY . .

# Build the Go binary
RUN go build -o server .

# Final lightweight stage
FROM alpine:latest AS runner

LABEL maintainer="ascii-art-web-dockerize Project"
LABEL project="ascii-art-web-dockerize"
LABEL description="Go web server that generates ASCII art and is containerized using Docker"
LABEL version="1.0"

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=build /app/server .

# Copy frontend files
COPY templates ./templates
COPY banners ./banners

# Application runs on port 8080
EXPOSE 8080

# Run the application
CMD ["./server"]
