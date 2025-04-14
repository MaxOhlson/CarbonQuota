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

type incomingData struct {
	MsgType string `json:"msgType"`
	Data    string `json:"data"`
}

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

		var data incomingData

		errJSON := json.Unmarshal(msgByte, &data)
		if errJSON != nil {
			log.Println("JSON error: ", errJSON)
			continue
		}

		fmt.Println(data.MsgType)

		switch data.MsgType {
		case "join":
			// sends all data necessery for client to display its city
			handleJoin(conn, data)

		case "logout":
			game.Manager.LogoutPlayer(client.username)
			delete(clients, conn)
			return

		case "build":
			// TODO: more then a sawmill change so it takes in data.type or something like that
			fmt.Println("building sawmill")
			if client.playerCity.ConstructBuilding("sawmill") {
				fmt.Println("kunde bygga sawmill")
			}
			// TODO: bara för test
			client.playerCity.SetCitizensBuilding("sawmill", 1)

		default:
			fmt.Println("default")
			fmt.Println(data.MsgType)

		}
	}
}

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

func handleJoin(conn *websocket.Conn, data incomingData) {
	usrname := data.Data

	client := clients[conn]
	client.username = usrname
	client.playerCity = game.Manager.LoginPlayer(usrname)
	clients[conn] = client

	fmt.Printf("log in id %d\n", client.playerCity.ID)

	statusStruct := game.Manager.GetStatus(usrname)
	outMessage := Message{
		MessageType: "statusInfo",
		Data:        statusStruct,
	}

	status, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("JSON marshal error:", err)
		return
	}

	err = conn.WriteMessage(websocket.TextMessage, status)
	if err != nil {
		log.Println("Write error (update response):", err)
		conn.Close()
		delete(clients, conn)
	}
}
