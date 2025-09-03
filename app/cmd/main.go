package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/r1i2t3/tailf/app/internals/constant"
	"github.com/r1i2t3/tailf/app/internals/handlers"
	"github.com/r1i2t3/tailf/app/internals/hub"
	"github.com/r1i2t3/tailf/app/internals/watcher"
)

var log_chan = make(chan string, 100)

func main() {
	// Below we are starting the log watcher and websocket broadcaster in other thread for good performance and scalability
	go watcher.TailLogs(constant.LOG_FILE_PATH, log_chan) // Start log watcher
	go hub.WebsocketHub.BroadcastMessage(log_chan)        // Start websocket broadcaster
	server := http.Server{
		Addr: "localhost:8000",
	}
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)
	http.HandleFunc("/logs", handlers.HandleLogRequest)
	fmt.Println("Server started at http://localhost:8000")
	err := server.ListenAndServe() // server listener will spawn new goroutine for every request
	if err != nil {
		log.Fatal(err)
	}
}
