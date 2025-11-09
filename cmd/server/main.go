//go:build windows
// +build windows

package main

import (
	"deskflowpro/pkg/clipboard/windows"
	"deskflowpro/pkg/config"
	wininput "deskflowpro/pkg/input/windows"
	"deskflowpro/pkg/protocol"
	"deskflowpro/pkg/service"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"
)

var (
	cfg          *config.Config
	clientConn   *protocol.Connection
	controlMutex sync.Mutex
	hasControl   = true // Server starts with control
	lastClipboard string
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			if err := service.Install(); err != nil {
				log.Fatalf("Failed to install service: %v", err)
			}
			fmt.Println("Service installed successfully")
			return
		case "uninstall":
			if err := service.Uninstall(); err != nil {
				log.Fatalf("Failed to uninstall service: %v", err)
			}
			fmt.Println("Service uninstalled successfully")
			return
		case "start":
			if err := service.Start(); err != nil {
				log.Fatalf("Failed to start service: %v", err)
			}
			fmt.Println("Service started successfully")
			return
		case "stop":
			if err := service.Stop(); err != nil {
				log.Fatalf("Failed to stop service: %v", err)
			}
			fmt.Println("Service stopped successfully")
			return
		}
	}

	// Run as service or console app
	if err := service.Run(run); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load configuration
	var err error
	cfg, err = config.Load("config.toml")
	if err != nil {
		return fmt.Errorf("failed to load config: %v", err)
	}

	log.Println("DeskFlowPro Server starting...")

	// Start clipboard monitoring
	if cfg.Clipboard.Enabled {
		go monitorClipboard()
	}

	// Start edge detection
	go monitorEdges()

	// Start server
	return startServer()
}

func startServer() error {
	addr := fmt.Sprintf("%s:%d", cfg.Server.Address, cfg.Server.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to start server: %v", err)
	}
	defer listener.Close()

	log.Printf("Server listening on %s", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		log.Printf("Client connected from %s", conn.RemoteAddr())
		clientConn = protocol.NewConnection(conn)

		// Handle client in goroutine
		go handleClient(clientConn)
	}
}

func handleClient(conn *protocol.Connection) {
	defer func() {
		conn.Close()
		clientConn = nil
		hasControl = true
		log.Println("Client disconnected")
	}()

	for {
		msg, err := conn.Receive()
		if err != nil {
			log.Printf("Error receiving message: %v", err)
			return
		}

		switch msg.Type {
		case protocol.MessageMouseMove:
			var data protocol.MouseMoveData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse move: %v", err)
				continue
			}
			wininput.MoveMouse(data.X, data.Y)

		case protocol.MessageMouseButton:
			var data protocol.MouseButtonData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse button: %v", err)
				continue
			}
			wininput.SendMouseButton(data.Button, data.Down)

		case protocol.MessageMouseScroll:
			var data protocol.MouseScrollData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling mouse scroll: %v", err)
				continue
			}
			wininput.SendMouseScroll(data.DeltaX, data.DeltaY)

		case protocol.MessageKeyPress:
			var data protocol.KeyData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling key press: %v", err)
				continue
			}
			wininput.SendKey(data.Key, data.ScanCode, true)

		case protocol.MessageKeyRelease:
			var data protocol.KeyData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling key release: %v", err)
				continue
			}
			wininput.SendKey(data.Key, data.ScanCode, false)

		case protocol.MessageClipboardText:
			var data protocol.ClipboardData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling clipboard: %v", err)
				continue
			}
			windows.SetText(data.Text)
			lastClipboard = data.Text

		case protocol.MessageControlSwitch:
			var data protocol.ControlSwitchData
			if err := msg.UnmarshalData(&data); err != nil {
				log.Printf("Error unmarshaling control switch: %v", err)
				continue
			}
			controlMutex.Lock()
			hasControl = !data.ToClient
			controlMutex.Unlock()
			log.Printf("Control switched to %s", map[bool]string{true: "server", false: "client"}[hasControl])
		}
	}
}

func monitorClipboard() {
	ticker := time.NewTicker(time.Duration(cfg.Clipboard.SyncInterval) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		text, err := windows.GetText()
		if err != nil {
			continue
		}

		if text != "" && text != lastClipboard {
			lastClipboard = text

			if clientConn != nil {
				msg, _ := protocol.NewMessage(protocol.MessageClipboardText, protocol.ClipboardData{Text: text})
				clientConn.Send(msg)
			}
		}
	}
}

func monitorEdges() {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		controlMutex.Lock()
		currentHasControl := hasControl
		controlMutex.Unlock()

		if !currentHasControl || clientConn == nil {
			continue
		}

		if wininput.IsAtScreenEdge(cfg.Screen.Edge, cfg.Screen.EdgeThreshold) {
			// Switch control to client
			controlMutex.Lock()
			hasControl = false
			controlMutex.Unlock()

			msg, _ := protocol.NewMessage(protocol.MessageControlSwitch, protocol.ControlSwitchData{ToClient: true})
			if clientConn != nil {
				clientConn.Send(msg)
				log.Println("Control switched to client (edge detected)")
			}

			// Wait a bit to avoid rapid switching
			time.Sleep(500 * time.Millisecond)
		}
	}
}
