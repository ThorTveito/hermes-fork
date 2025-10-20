# Stage 1: Build the Go app
FROM golang:1.25-alpine AS builder

# Installer git, som trengs for mod-henting
RUN apk add --no-cache git

WORKDIR /app
COPY . .
RUN go mod tidy && go build -o hermes ./cmd/hermes

# Stage 2: Final image with PowerShell and necessary modules
FROM mcr.microsoft.com/powershell:7.4-debian-bullseye-slim

# Install basic tools (optional, for debugging)
RUN apt-get update && apt-get install -y curl unzip less

# Install Exchange Online & Graph SDK PowerShell modules
RUN pwsh -c "Install-Module -Name ExchangeOnlineManagement -Force -Scope AllUsers; Install-Module -Name Microsoft.Graph -Force -Scope AllUsers"


# Copy Go binary from builder stage
WORKDIR /app
COPY --from=builder /app/hermes .
COPY --from=builder /app/groupMappings.json .


# Default entrypoint (change as needed)
ENTRYPOINT ["./main"]
CMD []
