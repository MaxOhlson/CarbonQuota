package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"CarbonQuest/game"
	"CarbonQuest/models"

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
			// här kan vi meddela alla andra att en stad/användare har försvunnit/loggat ut
			fmt.Printf("player %s disconnected\n", client.username)
			game.Manager.LogoutPlayer(client.username)
			// TODO: här borde cityn sparas till databasen och spelaren borde tas bort från världen
			// TODO: måste göra detta överallt som det kan bli fel och användare disconnectar, kanske går att göra med defer
			delete(clients, conn)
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
			// ska skicka all info som behövs för att visa användare resurser/buildings etc
			fmt.Println("username: ", data.Data)
			usrname := data.Data

			client.username = usrname
			client.playerCity = game.Manager.LoginPlayer(usrname) // should only add if new player otherwise get player city from database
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
				continue
			}

			err = conn.WriteMessage(websocket.TextMessage, status)
			if err != nil {
				log.Println("Write error (update response):", err)
				conn.Close()
				delete(clients, conn)
			}

		case "logout":
			// BUG: detta funkar inte
			game.Manager.LogoutPlayer(client.username)
			// TODO: här borde cityn sparas till databasen och spelaren borde tas bort från världen
			// TODO: måste göra detta överallt som det kan bli fel och användare disconnectar, kanske går att göra med defer

		case "build":
			// TODO: more then a sawmill
			fmt.Println("building sawmill")
			if client.playerCity.ConstructSawmill() {
				fmt.Println("kunde bygga sawmill")
			}

		default:
			fmt.Println("default")
			fmt.Println(data.MsgType)

		}
	}
}

type Message struct {
	MessageType string      `json:"messageType"`
	Data        interface{} `json:"data"`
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
