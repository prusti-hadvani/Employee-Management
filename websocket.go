package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type WebsocketConnection struct {
	connection *websocket.Conn
}

func (wsc *WebsocketConnection) Update(event EmployeeChangeEvent) {
	notificationMessage, err := json.Marshal(event)
	if err != nil {
		log.Println("error in convert data to byte", err)
		return
	}
	if err := wsc.connection.WriteMessage(websocket.TextMessage, notificationMessage); err != nil {
		log.Println("error writing response", err)
		return
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}
