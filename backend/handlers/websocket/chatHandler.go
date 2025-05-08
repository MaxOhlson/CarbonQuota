package websocket

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

func handleChat(data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	var chatMsg ChatMessage
	err = json.Unmarshal(jsonBytes, &chatMsg)
	if err != nil {
		log.Println("unmarshal error:", err)
		return
	}

	// Broadcast the message to all clients
	outMessage := Message{
		MessageType: "chatMessage",
		Data:        chatMsg,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal chat message:", err)
		return
	}

	// Send to all connected clients
	for _, c := range Clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
		if err != nil {
			log.Println("Write error in chat message to", c.username, ":", err)
			c.conn.Close()
			delete(Clients, c.conn)
		}
	}
}

func SendEventChatMessage(chatType string, message string, sender string) {
	msg := ChatMessage{
		ChatType: chatType,
		Sender:   sender,
		Content:  message,
	}

	outMessage := Message{
		MessageType: "chatMessage",
		Data:        msg,
	}
	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal chat message:", err)
		return
	}

	// Send to all connected clients
	for _, c := range Clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
		if err != nil {
			log.Println("Write error in chat message to", c.username, ":", err)
			c.conn.Close()
			delete(Clients, c.conn)
		}
	}
}
