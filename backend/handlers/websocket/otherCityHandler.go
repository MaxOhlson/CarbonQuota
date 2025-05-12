package websocket

import (
	"CarbonQuest/gamelogic/game"
	"encoding/json"
	"fmt"
	"log"

	"github.com/gorilla/websocket"
)

type visitCityMSG struct {
	Username string `json:"username"`
	CityName string `json:"cityName"`
}

func handleVisitCity(client *Client, data Message) {
	fmt.Println("Handling visitCity for", client.username)
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	var incomingMessage visitCityMSG
	err = json.Unmarshal(jsonBytes, &incomingMessage)
	if err != nil {
		log.Println("unmarshal error:", err)
		return
	}

	status := game.Manager.World.GetStatus(game.Manager.Database, incomingMessage.CityName)
	fmt.Println("Status for city", incomingMessage.CityName, ":", status)

	outMessage := Message{
		MessageType: "visitCityStatus",
		Data:        status,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		return
	}

	err = client.conn.WriteMessage(websocket.TextMessage, outMessageJSON)

	fmt.Println("Sending visitCityStatus to", client.username, ":", string(outMessageJSON))
	if err != nil {
		log.Println("Write error in tick to", client.username, ":", err)
		client.conn.Close()
		delete(Clients, client.conn)
	}

}
