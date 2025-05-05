package websocket

import (
	"encoding/json"
	"log"

	"CarbonQuest/gamelogic/game"

	"github.com/gorilla/websocket"
)

// Sends the status both private and global
func SendPrivateStatus(username string) {
	for _, client := range Clients {
		if client.username != username {
			continue
		}

		if client.playerCity == nil {
			return
		}

		status := game.Manager.GetStatus(username)

		outMessage := Message{
			MessageType: "statusInfo",
			Data:        status,
		}

		statusJSON, err := json.Marshal(outMessage)
		if err != nil {
			log.Println("Failed to marshal statusInfo:", err)
			return
		}

		err = client.conn.WriteMessage(websocket.TextMessage, statusJSON)
		if err != nil {
			log.Println("Write error in tick to", username, ":", err)
			client.conn.Close()
			delete(Clients, client.conn)
		}

		return
	}
}

func sendErrorMessage(client *Client, errorMessage ErrorMessage) {
	outMessage := Message{
		MessageType: "errorMessage",
		Data:        errorMessage,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		return
	}

	err = client.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
	if err != nil {
		log.Println("Write error in error message", client.username, ":", err)
		client.conn.Close()
		delete(Clients, client.conn)
	}
}
