package websocket

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/gorilla/websocket"
)

func handleChat(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	var chatMessage ChatMessage
	err = json.Unmarshal(jsonBytes, &chatMessage)
	if err != nil {
		log.Println("unmarshal error:", err)
		return
	}
	fmt.Println("Chat message received:", chatMessage)

	if chatMessage.Sender != client.username {
		log.Printf("Sender (%v) does not match client username (%v)\n", chatMessage.Sender, client.username)
		return
	}

	SendChatMessage(chatMessage.Sender, chatMessage.Receiver, chatMessage.Content)
}



func SendChatMessage(sender string, receiver string, content string) {
	chatMessage := ChatMessage{
		Sender:   sender,
		Receiver: receiver,
		Content:  content,
	}

	outMessage := Message{
		MessageType: "chatMessage",
		Data:        chatMessage,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal chat message:", err)
		return
	}

	// Send to all/receiver
	for _, c := range Clients {
		// Global: skicka till alla
		// Annars: skicka till sender och receiver
		if chatMessage.Receiver == "Global" || c.username == chatMessage.Sender || c.username == chatMessage.Receiver {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if err != nil {
				log.Println("Write error in chat message to", c.username, ":", err)
				c.conn.Close()
				delete(Clients, c.conn)
			}
		}
	}
}
