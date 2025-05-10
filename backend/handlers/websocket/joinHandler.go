package websocket

import (
	"CarbonQuest/gamelogic/game"
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

func handleJoin(conn *websocket.Conn, data Message) {
	username := data.Data.(string)

	client := Clients[conn]
	client.username = username
	client.playerCity = game.Manager.LoginPlayer(username)
	Clients[conn] = client

	payload := game.Manager.World.GetJsonBootStrap(username) // BootStrap + Status + MarketItems

	out := Message{MessageType: "static_payload", Data: payload}

	raw, err := json.Marshal(out)
	if err != nil { /* handle */
	}

	_ = conn.WriteMessage(websocket.TextMessage, raw)


	// TODO: tror inte det här behövs
	// send out all the market items that was stored in database to all clients
	outMarketItems := Message{MessageType: "sendDatabaseMarketItems", Data: payload.MyMarketItems}
	outMarketItemsJSON, err := json.Marshal(outMarketItems)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		return
	}
	for _, c := range Clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMarketItemsJSON)
		if err != nil {
			log.Println("Write error in error message", c.username, ":", err)
			c.conn.Close()
			delete(Clients, c.conn)
		}
	}

	SendChatMessage("System", "Global", "Player " + username + " has joined the game")
}
