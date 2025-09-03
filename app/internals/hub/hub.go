package hub

import (
	"sync"

	"github.com/gorilla/websocket"
)

// Hub is a custom data structure for storing web sockets clients. it has two things one clients map and clientMutex
// for handling concurrent read and write on the clients map
type Hub struct {
	clients     map[*websocket.Conn]bool
	clientMutex sync.RWMutex
}

// this function create new instance of Hub
func NewHub() *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]bool),
	}
}

var WebsocketHub = NewHub()

// Here we are binding new function to the Hub which  take argument of type  websocket client and stores it into the clients map
func (h *Hub) AddClient(wsClient *websocket.Conn) {
	h.clientMutex.Lock()
	h.clients[wsClient] = true
	h.clientMutex.Unlock()
}

// Here we are binding new function to the Hub which  take argument of type  websocket client and removes it from the clients map
func (h *Hub) RemoveClient(wsClient *websocket.Conn) {
	h.clientMutex.Lock()
	delete(h.clients, wsClient)
	wsClient.Close()
	h.clientMutex.Unlock()
}

// Here we are binging new function to the Hub which take argument of type log channel and broadcast it to all the client in the client map
func (h *Hub) BroadcastMessage(logChan chan string) {
	for log := range logChan {
		h.clientMutex.RLock()
		for client := range h.clients {
			err := client.WriteMessage(websocket.TextMessage, []byte(log))
			if err != nil {
				client.Close()
			}
		}
		h.clientMutex.RUnlock()
	}
}
