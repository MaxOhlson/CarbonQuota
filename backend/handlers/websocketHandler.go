package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"CarbonQuest/gamelogic/game"
	"CarbonQuest/gamelogic/models"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn       *websocket.Conn
	username   string
	playerCity *models.City
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var clients = make(map[*websocket.Conn]*Client)

type Message struct {
	MessageType string      `json:"messageType"`
	Data        interface{} `json:"data"`
}

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, errUpgrade := upgrader.Upgrade(w, r, nil)
	if errUpgrade != nil {
		log.Println("Upgrade error: ", errUpgrade)
	}

	defer conn.Close()

	client := &Client{conn: conn, username: "anonym"}
	clients[conn] = client

	for {
		_, msgByte, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error: ", err)
			fmt.Printf("player %s disconnected\n", client.username)
			game.Manager.LogoutPlayer(client.username)
			delete(clients, conn)
			return // viktigt att returnera så att den här funktionen och loopen stängs
		}

		var data Message

		errJSON := json.Unmarshal(msgByte, &data)
		if errJSON != nil {
			log.Println("JSON error: ", errJSON)
			continue
		}

		fmt.Println(data.MessageType)

		switch data.MessageType {
		case "join":
			// sends all data necessery for client to display its city
			handleJoin(conn, data)

		case "logout":
			game.Manager.LogoutPlayer(client.username)
			delete(clients, conn)
			return

		case "build":
			// TODO: behöver skicka någon typ av respons om det gick bra eller inte
			// så klienten kan skicka ut det
			buildingType := data.Data.(string)
			fmt.Println("building " + buildingType)
			if client.playerCity.ConstructBuilding(buildingType) {
				fmt.Println("kunde bygga " + buildingType)
			}else{
				fmt.Println("kunde inte bygga")
			}
			// TODO: bara för test
			client.playerCity.SetCitizensBuilding(buildingType, 1)
		case "setCitizens":
			// TODO:behöver ta in namnet på building samt antalet citizens

		default:
			fmt.Println("default")
			fmt.Println(data.MessageType)

		}
	}
}

// Sends the status both private and global
func SendPrivateStatus(username string) {
	for _, client := range clients {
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
			delete(clients, client.conn)
		}

		return
	}
}

// handler.go
func handleJoin(conn *websocket.Conn, data Message) {
    username := data.Data.(string)

    client := clients[conn]
    client.username   = username
    client.playerCity = game.Manager.LoginPlayer(username)
    clients[conn]     = client

    payload := game.Manager.World.GetJsonBootStrap(username) // BootStrap + Status

    out := Message{MessageType: "static_payload", Data: payload}

    raw, err := json.Marshal(out)
    if err != nil { /* handle */ }

    _ = conn.WriteMessage(websocket.TextMessage, raw)
}
