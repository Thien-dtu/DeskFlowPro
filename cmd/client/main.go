//go:build linux
// +build linux

package main

import (
	"deskflowpro/pkg/clipboard/linux"
	"deskflowpro/pkg/config"
	linuxinput "deskflowpro/pkg/input/linux"
	"deskflowpro/pkg/protocol"
	"deskflowpro/pkg/service"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

var (
	cfg          *config.Config
	serverConn   *protocol.Connection
	controlMutex sync.Mutex
	hasControl   = false // Client starts without control
	lastClipboard string
	lastMouseX, lastMouseY int
)

func main() {
	// Run as service or console app
	if err := service.Run(run); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Initialize X11
	if err := linuxinput.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize input: %v", err)
	}
	defer linuxinput.Cleanup()

	if err := linux.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize clipboard: %v", err)
	}
	defer linux.Cleanup()

	// Load configuration
	var err error
	cfg, err = config.Load("config.toml")
	if err != nil {
		return fmt.Errorf("failed to load config: %v", err)
	}

	log.Println("DeskFlowPro Client starting...")

	// Start clipboard monitoring
	if cfg.Clipboard.Enabled {
		go monitorClipboard()
	}

	// Connect to server with retry
	for {
		if err := connectToServer(); err != nil {
			log.Printf("Failed to connect to server: %v", err)
			log.Println("Retrying in 5 seconds...")
			time.Sleep(5 * time.Second)
			continue
		}
		// Connection lost, retry
		time.Sleep(5 * time.Second)
	}
}

func connectToServer() error {
	addr := fmt.Sprintf("%s:%d", cfg.Client.ServerAddress, cfg.Client.ServerPort)
	log.Printf("Connecting to server at %s...", addr)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}

	serverConn = protocol.NewConnection(conn)
	log.Println("Connected to server")

	// Start monitoring mouse when we have control
	go monitorMouse()

	// Handle server messages
	return handleServer(serverConn)
}

func handleServer(conn *protocol.Connection) error {
	defer func() {
		conn.Close()
		serverConn = nil
		controlMutex.Lock()
		hasControl = false
		controlMutex.Unlock()
		log.Println("Disconnected from server")
	}()

	for {
		msg, err := conn.Receive()
		if err != nil {
			return err
		}

		switch msg.Type {
		case protocol.MessageMouseMove:
			var data protocol.MouseMoveData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse move: %v", err)
				continue
			}
			linuxinput.MoveMouse(data.X, data.Y)
			lastMouseX, lastMouseY = data.X, data.Y

		case protocol.MessageMouseButton:
			var data protocol.MouseButtonData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse button: %v", err)
				continue
			}
			linuxinput.SendMouseButton(data.Button, data.Down)

		case protocol.MessageMouseScroll:
			var data protocol.MouseScrollData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse scroll: %v", err)
				continue
			}
			linuxinput.SendMouseScroll(data.DeltaX, data.DeltaY)

		case protocol.MessageKeyPress:
			var data protocol.KeyData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling key press: %v", err)
				continue
			}
			linuxinput.SendKey(data.Key, data.ScanCode, true)

		case protocol.MessageKeyRelease:
			var data protocol.KeyData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling key release: %v", err)
				continue
			}
			linuxinput.SendKey(data.Key, data.ScanCode, false)

		case protocol.MessageClipboardText:
			var data protocol.ClipboardData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling clipboard: %v", err)
				continue
			}
			linux.SetText(data.Text)
			lastClipboard = data.Text

		case protocol.MessageControlSwitch:
			var data protocol.ControlSwitchData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling control switch: %v", err)
				continue
			}
			controlMutex.Lock()
			hasControl = data.ToClient
			controlMutex.Unlock()
			log.Printf("Control switched to %s", map[bool]string{true: "client", false: "server"}[hasControl])
		}
	}
}

func monitorClipboard() {
	ticker := time.NewTicker(time.Duration(cfg.Clipboard.SyncInterval) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		text, err := linux.GetText()
		if err != nil {
			continue
		}

		if text != "" && text != lastClipboard {
			lastClipboard = text

			if serverConn != nil {
				msg, _ := protocol.NewMessage(protocol.MessageClipboardText, protocol.ClipboardData{Text: text})
				serverConn.Send(msg)
			}
		}
	}
}

func monitorMouse() {
	ticker := time.NewTicker(16 * time.Millisecond) // ~60fps
	defer ticker.Stop()

	for range ticker.C {
		controlMutex.Lock()
		currentHasControl := hasControl
		controlMutex.Unlock()

		if !currentHasControl || serverConn == nil {
			continue
		}

		// Get current mouse position
		x, y, err := linuxinput.GetCursorPosition()
		if err != nil {
			continue
		}

		// Send mouse movement if position changed
		if x != lastMouseX || y != lastMouseY {
			msg, _ := protocol.NewMessage(protocol.MessageMouseMove, protocol.MouseMoveData{X: x, Y: y})
			if serverConn != nil {
				serverConn.Send(msg)
			}
			lastMouseX, lastMouseY = x, y
		}

		// Check for edge to switch back to server
		edge := getOppositeEdge(cfg.Screen.Edge)
		if linuxinput.IsAtScreenEdge(edge, cfg.Screen.EdgeThreshold) {
			// Switch control back to server
			controlMutex.Lock()
			hasControl = false
			controlMutex.Unlock()

			msg, _ := protocol.NewMessage(protocol.MessageControlSwitch, protocol.ControlSwitchData{ToClient: false})
			if serverConn != nil {
				serverConn.Send(msg)
				log.Println("Control switched to server (edge detected)")
			}

			// Wait a bit to avoid rapid switching
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func getOppositeEdge(edge string) string {
	switch edge {
	case "left":
		return "right"
	case "right":
		return "left"
	case "top":
		return "bottom"
	case "bottom":
		return "top"
	}
	return "left"
}
