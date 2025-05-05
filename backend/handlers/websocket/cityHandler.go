package websocket

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/gorilla/websocket"
)

func handleBuyBuilding(client *Client, data Message) {
	outMessage := Message{
		MessageType: "errorMessage",
		Data:        ErrorMessage{IsSuccess: false, Message: "Failed to purchase building"},
	}

	buildingType := data.Data.(string)
	fmt.Println("building " + buildingType)
	if client.playerCity.ConstructBuilding(buildingType) {
		fmt.Println("kunde bygga " + buildingType)
		outMessage.Data = ErrorMessage{IsSuccess: true, Message: "Successfully purchased building"}
	} else {
		fmt.Println("kunde inte bygga")
	}

	// Send out the message if we could build or not to client
	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		return
	}

	err = client.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
	if err != nil {
		log.Println("Write error in tick to", client.username, ":", err)
		client.conn.Close()
		delete(Clients, client.conn)
	}
}

func setCitizensHandler(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	var setCitizens setCitizensMSG
	err = json.Unmarshal(jsonBytes, &setCitizens)
	if err != nil {
		log.Println("unmarshal error:", err)
		return
	}
	fmt.Println("building ", setCitizens.BuildingType)
	fmt.Println("set citizens", setCitizens.Citizens)

	errorMessage := ErrorMessage{IsSuccess: false, Message: "Failed to set citizens"}
	if client.playerCity.SetCitizensBuilding(setCitizens.BuildingType, setCitizens.Citizens) {
		errorMessage = ErrorMessage{IsSuccess: true, Message: "Successfully set citizens"}
	}
	sendErrorMessage(client, errorMessage)
}
