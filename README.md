# DeskFlowPro

A high-performance cross-platform KVM software that shares mouse, keyboard, and clipboard between Windows and Linux (Zorin) systems over LAN.

## Features

- **Mouse Sharing**: Seamlessly move your mouse between systems by moving to screen edges
- **Keyboard Sharing**: Keyboard input follows mouse control
- **Clipboard Sync**: Automatic clipboard synchronization between systems
- **Service Mode**: Runs as a background service on both Windows and Linux
- **Optimized**: Written in Go for performance and reliability
- **Secure**: LAN-only communication with configurable encryption

## Architecture

- **Windows Server**: Hosts the service and monitors for edge triggers
- **Zorin Client**: Connects to Windows server and receives/sends input events

## Installation

### Prerequisites

- Go 1.21 or higher
- Windows 10/11 (for server)
- Zorin OS / Ubuntu-based Linux (for client)

### Building

**On Windows (Server):**
```cmd
scripts\build-windows.bat
```

**On Linux (Client):**
```bash
chmod +x scripts/build-linux.sh
./scripts/build-linux.sh
```

### Configuration

Edit `config.toml` to configure:
- Server IP address and port
- Screen positions (left/right/top/bottom edge)
- Hotkeys
- Clipboard sync settings

### Installing as Service

**Windows:**
```cmd
deskflowpro-server.exe install
deskflowpro-server.exe start
```

**Linux:**
```bash
sudo ./scripts/install-service.sh
```

## Configuration Example

```toml
[server]
address = "0.0.0.0"
port = 24800

[client]
server_address = "192.168.1.100"
server_port = 24800

[screen]
edge = "right"  # Which edge triggers switch: left, right, top, bottom
edge_threshold = 5  # Pixels from edge to trigger

[clipboard]
enabled = true
sync_interval = 500  # milliseconds
```

## Usage

1. Start the server on Windows
2. Start the client on Zorin
3. Move your mouse to the configured edge to switch control
4. Keyboard and clipboard follow automatically

## License

MIT License
