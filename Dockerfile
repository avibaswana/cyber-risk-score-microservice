# Use Go 1.24 Alpine as the base image
FROM golang:1.24-alpine

# Install dependencies: git, bash, and curl (curl is not needed anymore)
RUN apk update && apk add --no-cache git bash

# Set the working directory in the container
WORKDIR /app

# Copy Go module files and download dependencies
COPY go.* ./
RUN go mod download

# Install air-verse for live reloading
RUN go install github.com/air-verse/air@latest

# Copy the entire project
COPY . .

# Expose the port the app will run on
EXPOSE 8080

# Start air-verse to enable live reloading during development
CMD ["air"] 