#!/bin/bash

# DeskFlowPro Client Service Installer for Linux

set -e

echo "Installing DeskFlowPro Client Service..."

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root (use sudo)"
    exit 1
fi

# Get the current user (the one who invoked sudo)
REAL_USER=${SUDO_USER:-$USER}

# Copy binary
echo "Copying binary to /usr/local/bin..."
cp ../deskflowpro-client /usr/local/bin/
chmod +x /usr/local/bin/deskflowpro-client

# Create config directory
echo "Creating config directory..."
mkdir -p /etc/deskflowpro

# Copy config if it doesn't exist
if [ ! -f /etc/deskflowpro/config.toml ]; then
    echo "Copying default config..."
    cp ../config.toml /etc/deskflowpro/
    echo "Please edit /etc/deskflowpro/config.toml with your server IP address"
fi

# Update service file with actual username
echo "Installing systemd service..."
sed "s/YOUR_USERNAME/$REAL_USER/g" deskflowpro-client.service > /tmp/deskflowpro-client.service
cp /tmp/deskflowpro-client.service /etc/systemd/system/
rm /tmp/deskflowpro-client.service

# Reload systemd
echo "Reloading systemd..."
systemctl daemon-reload

# Enable service
echo "Enabling service..."
systemctl enable deskflowpro-client.service

echo ""
echo "Installation complete!"
echo ""
echo "Next steps:"
echo "1. Edit /etc/deskflowpro/config.toml with your Windows server IP"
echo "2. Start the service: sudo systemctl start deskflowpro-client"
echo "3. Check status: sudo systemctl status deskflowpro-client"
echo "4. View logs: sudo journalctl -u deskflowpro-client -f"
