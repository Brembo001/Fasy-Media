package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type RoomMessage struct {
	Type     string  `json:"type"` // join, leave, play, pause, seek, sync, chat
	Room     string  `json:"room"`
	Sender   string  `json:"sender"`
	Position float64 `json:"position,omitempty"`
	Playing  bool    `json:"playing,omitempty"`
	Text     string  `json:"text,omitempty"`
}

type roomClient struct {
	username string
	conn     *websocket.Conn
	send     chan []byte
}

// RoomHub manages Watch Together WebSocket rooms.
type RoomHub struct {
	mu       sync.RWMutex
	rooms    map[string]map[*roomClient]struct{}
	upgrader websocket.Upgrader
}

func NewRoomHub() *RoomHub {
	return &RoomHub{
		rooms: make(map[string]map[*roomClient]struct{}),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
	}
}

func (rh *RoomHub) ServeRoomWS(w http.ResponseWriter, r *http.Request, roomCode, username string) {
	conn, err := rh.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("room ws upgrade error: %v", err)
		return
	}

	c := &roomClient{
		username: username,
		conn:     conn,
		send:     make(chan []byte, 32),
	}

	rh.mu.Lock()
	if rh.rooms[roomCode] == nil {
		rh.rooms[roomCode] = make(map[*roomClient]struct{})
	}
	rh.rooms[roomCode][c] = struct{}{}
	rh.mu.Unlock()

	rh.broadcastRoom(roomCode, c, RoomMessage{
		Type:   "join",
		Room:   roomCode,
		Sender: username,
		Text:   username + " joined the room",
	})

	go func() {
		defer conn.Close()
		for msg := range c.send {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var msg RoomMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		msg.Room = roomCode
		msg.Sender = username
		rh.broadcastRoom(roomCode, c, msg)
	}

	rh.mu.Lock()
	if members, ok := rh.rooms[roomCode]; ok {
		delete(members, c)
		if len(members) == 0 {
			delete(rh.rooms, roomCode)
		}
	}
	close(c.send)
	rh.mu.Unlock()

	rh.broadcastRoom(roomCode, nil, RoomMessage{
		Type:   "leave",
		Room:   roomCode,
		Sender: username,
		Text:   username + " left the room",
	})
}

func (rh *RoomHub) broadcastRoom(roomCode string, exclude *roomClient, msg RoomMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	rh.mu.RLock()
	defer rh.mu.RUnlock()
	for c := range rh.rooms[roomCode] {
		if exclude != nil && c == exclude && msg.Type != "chat" {
			continue
		}
		select {
		case c.send <- data:
		default:
		}
	}
}
