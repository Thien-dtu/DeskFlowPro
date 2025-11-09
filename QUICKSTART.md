# DeskFlowPro Quick Start

5-minute setup guide for sharing mouse/keyboard/clipboard between Windows and Zorin.

## Prerequisites Checklist

- [ ] Go 1.21+ installed on both systems
- [ ] Both systems on same network
- [ ] Administrator/sudo access on both systems

## Quick Setup

### 1. Get Windows IP Address
**On Windows:** Open Command Prompt
```cmd
ipconfig
```
Note your IPv4 address (e.g., `192.168.1.100`)

### 2. Build Applications

**On Windows:**
```cmd
cd D:\Tools\DeskFlowPro
scripts\build-windows.bat
```

**On Zorin:**
```bash
cd /path/to/DeskFlowPro
chmod +x scripts/build-linux.sh
./scripts/build-linux.sh
```

### 3. Configure Zorin Client
**On Zorin:** Edit `config.toml`
```bash
nano config.toml
```

Update server IP:
```toml
[client]
server_address = "192.168.1.100"  # Your Windows IP here
```

Set screen edge based on your layout:
```toml
[screen]
edge = "right"  # Options: left, right, top, bottom
```

### 4. Open Windows Firewall
**On Windows:** PowerShell (as Administrator)
```powershell
New-NetFirewallRule -DisplayName "DeskFlowPro" -Direction Inbound -Protocol TCP -LocalPort 24800 -Action Allow
```

### 5. Test It

**On Windows:**
```cmd
deskflowpro-server.exe
```

**On Zorin:**
```bash
./deskflowpro-client
```

**Test:** Move your mouse to the configured edge! 🎉

### 6. Install as Service (Optional)

**On Windows:**
```cmd
deskflowpro-server.exe install
deskflowpro-server.exe start
```

**On Zorin:**
```bash
cd scripts
sudo ./install-service.sh
sudo nano /etc/deskflowpro/config.toml  # Update IP if needed
sudo systemctl start deskflowpro-client
```

## Monitor Layout Examples

**Windows LEFT ← → Zorin RIGHT:**
```toml
[screen]
edge = "right"
```

**Zorin LEFT ← → Windows RIGHT:**
```toml
[screen]
edge = "left"
```

**Windows TOP ↕ Zorin BOTTOM:**
```toml
[screen]
edge = "bottom"
```

## Troubleshooting

**Can't connect?**
- Check firewall on Windows
- Verify IP address is correct
- Ping Windows from Zorin: `ping <windows-ip>`

**Mouse not switching?**
- Verify edge setting matches your layout
- Try increasing `edge_threshold = 10` in config.toml

**View Zorin logs:**
```bash
sudo journalctl -u deskflowpro-client -f
```

## Full Documentation

See `INSTALL.md` for complete installation and troubleshooting guide.

## How It Works

1. Move mouse to screen edge on Windows → Control switches to Zorin
2. Move mouse to opposite edge on Zorin → Control switches back to Windows
3. Keyboard follows mouse control
4. Clipboard syncs automatically in both directions

Enjoy seamless control across your systems! 🚀
