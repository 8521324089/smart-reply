package websocket

import (
	"github.com/gorilla/websocket"
)

var Clients = make(map[uint]*websocket.Conn)

func Register(userID uint, conn *websocket.Conn) {
	Clients[userID] = conn
}

func SendReplies(userID uint, data interface{}) {
	if conn, ok := Clients[userID]; ok {
		conn.WriteJSON(data)
	}
}
