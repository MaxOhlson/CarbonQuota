package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn     *websocket.Conn
	username string
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var clients = make(map[*websocket.Conn]*Client)

type incomingData struct {
	MsgType string `json:"msgType"`
	Data    string `json:"data"` // TODO: kanske ändra till mer avancerade structs senare när det behövs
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
			// vad för data vill vi ha?
			//  - struct med own resources
			//  - struct med global resources
			//  - struct med buildings man inte äger
			//  - struct med buildings man äger
			var statusStruct Status // = world.getStatus(username)
			// tillfällig
			statusStruct = Status{
				OwnedBuildings:    []string{"sawmill"},
				NotOwnedBuildings: []string{"mine"},
				PrivateResources:  map[string]int{"wood": 50},
				GlobalResources:   map[string]int{"wood": 50},
			}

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

		case "build":
			fmt.Println("building sawmill")
		default:
			fmt.Println("default")
			fmt.Println(data.MsgType)

		}
	}
}

// TODO: var ska denna ligga
type Status struct {
	// array buildings not owned
	OwnedBuildings    []string       `json:"ownedBuildings"` // array buildnings owned
	NotOwnedBuildings []string       `json:"notOwnedBuildings"`
	PrivateResources  map[string]int `json:"privateResources"` // ResourceType? ska vi ha detta eller string?
	GlobalResources   map[string]int `json:"globalResources"`
}

type Message struct {
	MessageType string      `json:"messageType"`
	Data        interface{} `json:"data"`
}
