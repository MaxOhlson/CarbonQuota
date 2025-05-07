package websocket

import (
	"encoding/json"
	"log"

	"CarbonQuest/gamelogic/game"

	"github.com/gorilla/websocket"
)

// Sends message to frontend notifying that people migrated there
// in future count will be used, now allways 0 will be sent
func SendNewCitizens(usernames []string, diff int, incomming bool) {
    // Build lookup set
    targets := make(map[string]struct{}, len(usernames))
    for _, u := range usernames {
        targets[u] = struct{}{}
    }

	messageType := "outgoingCitizens"
	if incomming {
		messageType = "incomingCitizens"
	}

    // Prepare envelope once
    out := Message{
        MessageType: messageType,
        Data:        NewCitizensMSG{Count: diff},
    }
    raw, err := json.Marshal(out)
    if err != nil {
        log.Println("ws: failed to marshal newCitizens:", err)
        return
    }

    // Send only to matching clients
    for conn, client := range Clients {
        if _, ok := targets[client.username]; !ok {
            continue
        }
        if err := client.conn.WriteMessage(websocket.TextMessage, raw); err != nil {
            log.Printf("ws: error sending newCitizens to %s: %v\n", client.username, err)
            client.conn.Close()
            delete(Clients, conn)
        }
    }
}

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
