package handlers

import (
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/r1i2t3/tailf/app/internals/constant"
	"github.com/r1i2t3/tailf/app/internals/hub"
	"github.com/r1i2t3/tailf/app/internals/watcher"
)

// It is websocket upgrader which transform standard handler into websocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// It is a endpoint for handling log requests
func HandleLogRequest(w http.ResponseWriter, r *http.Request) {
	wsClient, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade connection", http.StatusInternalServerError)
		return
	}
	hub.WebsocketHub.AddClient(wsClient)                           // function for adding new client in the websocket
	defer hub.WebsocketHub.RemoveClient(wsClient)                  // function for removing client from the websocket
	logs, err := watcher.ReadChunkLogs(constant.LOG_FILE_PATH, 10) // Reading last 10 lines of logs.
	if err != nil {
		http.Error(w, "Failed to read log file", http.StatusInternalServerError)
		return
	}
	for _, log := range logs {
		wsClient.WriteMessage(websocket.TextMessage, []byte(log)) // Sending last 10 lines of logs to the current client
	}
	for {
		_, _, err := wsClient.ReadMessage()
		if err != nil {
			break
		}
	}
}
