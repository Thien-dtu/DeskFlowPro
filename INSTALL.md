# DeskFlowPro Installation Guide

Complete guide for setting up DeskFlowPro to share mouse, keyboard, and clipboard between Windows and Zorin OS.

## Prerequisites

### Windows (Server)
- Windows 10 or 11
- Go 1.21 or higher: https://go.dev/dl/
- Administrator privileges

### Zorin OS (Client)
- Zorin OS 16+ or Ubuntu-based Linux
- Go 1.21 or higher
- X11 development libraries
- Root/sudo access

## Step 1: Install Go

### On Windows:
1. Download Go from https://go.dev/dl/
2. Run the installer
3. Open Command Prompt and verify: `go version`

### On Zorin:
```bash
# Download and install Go
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify
go version
```

## Step 2: Build the Applications

### On Windows (Server):
```cmd
cd D:\Tools\DeskFlowPro
scripts\build-windows.bat
```

This will create `deskflowpro-server.exe` in the project root.

### On Zorin (Client):
```bash
cd /path/to/DeskFlowPro
chmod +x scripts/build-linux.sh
./scripts/build-linux.sh
```

This will create `deskflowpro-client` in the project root.

## Step 3: Configure

### Find Your Windows IP Address:
```cmd
ipconfig
```
Look for "IPv4 Address" (e.g., 192.168.1.100)

### Edit Configuration on Zorin:
```bash
nano config.toml
```

Update the `server_address` under `[client]` section:
```toml
[client]
server_address = "192.168.1.100"  # Your Windows IP
server_port = 24800
```

### Configure Screen Edge:
Edit the `[screen]` section to match your monitor layout:
```toml
[screen]
edge = "right"  # Change to: left, right, top, or bottom
edge_threshold = 5
```

**Example layouts:**

```
Windows on LEFT, Zorin on RIGHT:
[screen]
edge = "right"  # Move mouse to right edge of Windows to switch to Zorin

Zorin on LEFT, Windows on RIGHT:
[screen]
edge = "left"   # Move mouse to left edge of Windows to switch to Zorin

Windows on TOP, Zorin on BOTTOM:
[screen]
edge = "bottom" # Move mouse to bottom edge of Windows to switch to Zorin
```

## Step 4: Install as Service

### On Windows:
```cmd
# Install the service
deskflowpro-server.exe install

# Start the service
deskflowpro-server.exe start

# Check Windows Services (services.msc) to verify it's running
```

### On Zorin:
```bash
cd scripts
chmod +x install-service.sh
sudo ./install-service.sh

# Edit the config with your Windows IP
sudo nano /etc/deskflowpro/config.toml

# Start the service
sudo systemctl start deskflowpro-client

# Check status
sudo systemctl status deskflowpro-client
```

## Step 5: Configure Firewall

### On Windows:
1. Open Windows Defender Firewall
2. Click "Advanced settings"
3. Click "Inbound Rules" → "New Rule"
4. Select "Port" → Next
5. Select "TCP" and enter "24800" → Next
6. Select "Allow the connection" → Next
7. Check all profiles → Next
8. Name it "DeskFlowPro" → Finish

Or use PowerShell (as Administrator):
```powershell
New-NetFirewallRule -DisplayName "DeskFlowPro" -Direction Inbound -Protocol TCP -LocalPort 24800 -Action Allow
```

## Step 6: Test the Connection

### Testing Mode (Before Installing as Service):

**On Windows:**
```cmd
deskflowpro-server.exe
```

**On Zorin:**
```bash
./deskflowpro-client
```

You should see:
- Windows: "Server listening on 0.0.0.0:24800"
- Zorin: "Connected to server"

### Test the Edge Trigger:
1. Move your mouse to the configured edge on Windows
2. The mouse should appear on the Zorin screen
3. Move to the opposite edge on Zorin to return control to Windows

## Troubleshooting

### Client can't connect:
1. Check Windows firewall (port 24800)
2. Verify IP address in config.toml
3. Ping Windows from Zorin: `ping 192.168.1.100`
4. Check server is running: `netstat -an | findstr 24800` (Windows)

### Mouse not switching:
1. Check edge configuration matches your monitor layout
2. Try increasing `edge_threshold` to 10 or 15
3. Check logs for "edge detected" messages

### Clipboard not syncing:
1. Verify `clipboard.enabled = true` in config.toml
2. On Linux, ensure X11 clipboard is working
3. Check logs for clipboard errors

### View Logs:

**Windows (if running as console):**
- Output appears in the console

**Zorin:**
```bash
# View service logs
sudo journalctl -u deskflowpro-client -f

# View last 50 lines
sudo journalctl -u deskflowpro-client -n 50
```

## Uninstalling

### Windows:
```cmd
# Stop and remove service
deskflowpro-server.exe stop
deskflowpro-server.exe uninstall

# Delete files
del deskflowpro-server.exe
```

### Zorin:
```bash
# Stop and disable service
sudo systemctl stop deskflowpro-client
sudo systemctl disable deskflowpro-client

# Remove files
sudo rm /etc/systemd/system/deskflowpro-client.service
sudo rm /usr/local/bin/deskflowpro-client
sudo rm -rf /etc/deskflowpro

# Reload systemd
sudo systemctl daemon-reload
```

## Advanced Configuration

### Change Port:
Edit both Windows and Zorin config.toml:
```toml
[server]
port = 12345  # Windows

[client]
server_port = 12345  # Zorin
```

### Disable Clipboard Sync:
```toml
[clipboard]
enabled = false
```

### Adjust Clipboard Sync Speed:
```toml
[clipboard]
sync_interval = 1000  # Check every 1 second instead of 500ms
```

## Network Recommendations

- Use wired Ethernet for best latency
- Ensure both devices are on the same subnet
- Static IP addresses recommended for stability
- If using WiFi, ensure both devices use 5GHz band

## Security Notes

- DeskFlowPro is designed for trusted LAN use only
- Traffic is not encrypted in this version
- Do not expose port 24800 to the internet
- Only allow connections from trusted devices on your local network
