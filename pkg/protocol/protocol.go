package protocol

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
)

// MessageType defines the type of message being sent
type MessageType uint8

const (
	// Input events
	MessageMouseMove MessageType = iota
	MessageMouseButton
	MessageMouseScroll
	MessageKeyPress
	MessageKeyRelease

	// Clipboard events
	MessageClipboardText

	// Control events
	MessageControlSwitch
	MessageHeartbeat
	MessageHandshake
)

// Message represents a protocol message
type Message struct {
	Type MessageType     `json:"type"`
	Data json.RawMessage `json:"data"`
}

// MouseMoveData contains mouse movement information
type MouseMoveData struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// MouseButtonData contains mouse button information
type MouseButtonData struct {
	Button int  `json:"button"` // 1=left, 2=middle, 3=right
	Down   bool `json:"down"`
}

// MouseScrollData contains mouse scroll information
type MouseScrollData struct {
	DeltaX int `json:"delta_x"`
	DeltaY int `json:"delta_y"`
}

// KeyData contains keyboard information
type KeyData struct {
	Key      uint32 `json:"key"`       // Virtual key code
	ScanCode uint32 `json:"scan_code"` // Hardware scan code
	Char     rune   `json:"char"`      // Unicode character
}

// ClipboardData contains clipboard information
type ClipboardData struct {
	Text string `json:"text"`
}

// ControlSwitchData contains control switch information
type ControlSwitchData struct {
	ToClient bool `json:"to_client"` // true = switch to client, false = switch to server
}

// Connection wraps a network connection with protocol methods
type Connection struct {
	conn net.Conn
}

// NewConnection creates a new protocol connection
func NewConnection(conn net.Conn) *Connection {
	return &Connection{conn: conn}
}

// Send sends a message over the connection
func (c *Connection) Send(msg *Message) error {
	// Encode message to JSON
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Send length prefix (4 bytes)
	length := uint32(len(data))
	if err := binary.Write(c.conn, binary.BigEndian, length); err != nil {
		return err
	}

	// Send message data
	_, err = c.conn.Write(data)
	return err
}

// Receive receives a message from the connection
func (c *Connection) Receive() (*Message, error) {
	// Read length prefix
	var length uint32
	if err := binary.Read(c.conn, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	// Sanity check
	if length > 1024*1024 { // 1MB max
		return nil, io.ErrShortBuffer
	}

	// Read message data
	data := make([]byte, length)
	if _, err := io.ReadFull(c.conn, data); err != nil {
		return nil, err
	}

	// Decode message
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// Close closes the connection
func (c *Connection) Close() error {
	return c.conn.Close()
}

// NewMessage creates a new message with the given type and data
func NewMessage(msgType MessageType, data interface{}) (*Message, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &Message{
		Type: msgType,
		Data: jsonData,
	}, nil
}

// UnmarshalData unmarshals the message data into the provided struct
func (m *Message) UnmarshalData(v interface{}) error {
	return json.Unmarshal(m.Data, v)
}
