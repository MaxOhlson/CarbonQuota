package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"CarbonQuest/gamelogic/game"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, errUpgrade := upgrader.Upgrade(w, r, nil)
	if errUpgrade != nil {
		log.Println("Upgrade error: ", errUpgrade)
	}

	defer conn.Close()

	client := &Client{conn: conn, username: "anonym"}
	Clients[conn] = client

	for {
		_, msgByte, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error: ", err)
			fmt.Printf("player %s disconnected\n", client.username)
			game.Manager.LogoutPlayer(client.username)
			SendChatMessage("System", "Global", fmt.Sprintf("Player %s disconnected", client.username))
			delete(Clients, conn)
			return // viktigt att returnera så att den här funktionen och loopen stängs
		}

		var data Message

		errJSON := json.Unmarshal(msgByte, &data)
		if errJSON != nil {
			log.Println("JSON error: ", errJSON)
			continue
		}

		fmt.Println("messageType: ", data.MessageType)
		fmt.Println("data: ", data.Data)

		switch data.MessageType {
		case "join":
			// sends all data necessery for client to display its city
			handleJoin(conn, data)

		case "chatMessage":
			// Handle chat messages
			handleChat(client, data)

		case "logout":
			game.Manager.LogoutPlayer(client.username)
			SendChatMessage("System", "Global", fmt.Sprintf("Player %s logged out", client.username))
			delete(Clients, conn)
			// vill avsluta loopen här
			return

		case "build":
			handleBuyBuilding(client, data)
		case "setCitizens":
			setCitizensHandler(client, data)
		case "addMarketItem":
			handleAddMarketItem(client, data)

		case "buyMarketItem":
			handleBuyMarketItem(client, data)

		case "removeMarketItem":
			handleRemoveMarketItem(client, data)

		case "sellToSystem":
			handleSellToSystem(client, data)

		case "visitCity":
			handleVisitCity(client, data)

		default:
			fmt.Println("default, message: ", data.MessageType)
		}
	}
}
