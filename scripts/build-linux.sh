#!/bin/bash

# DeskFlowPro Linux Client Build Script

set -e

echo "Building DeskFlowPro Client for Linux..."

# Navigate to project root
cd "$(dirname "$0")/.."

# Install dependencies if needed
echo "Checking dependencies..."
if ! pkg-config --exists x11 xtst; then
    echo "Installing required X11 development libraries..."
    sudo apt-get update
    sudo apt-get install -y libx11-dev libxtst-dev
fi

# Download Go dependencies
echo "Downloading Go dependencies..."
go mod download
go mod tidy

# Build client (Linux only)
echo "Building client executable..."
go build -ldflags="-s -w" -o deskflowpro-client ./cmd/client

if [ $? -eq 0 ]; then
    echo ""
    echo "Build successful!"
    echo "Executable: deskflowpro-client"
    echo ""
    echo "To install as a service:"
    echo "  cd scripts"
    echo "  sudo ./install-service.sh"
    echo ""
    echo "To run in console mode (for testing):"
    echo "  ./deskflowpro-client"
else
    echo ""
    echo "Build failed!"
    exit 1
fi
