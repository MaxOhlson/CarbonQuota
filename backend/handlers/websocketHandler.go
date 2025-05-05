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

// TODO: refactoring till json.rawmessage och sedan kanske ha en egen outMessage
type Message struct {
	MessageType string      `json:"messageType"`
	Data        interface{} `json:"data"`
}

// Add new chat message type
type ChatMessage struct {
	Sender  string `json:"sender"`
	Content string `json:"content"`
}

type addMarketItemMSG struct {
	Resource string `json:"resource"`
	Quantity int    `json:"quantity"`
	Cost     int    `json:"cost"`
}

// Denna används för att skicka ut ett market item, all info som behövs
// NOTE: nu finns det en likadan som måste matcha i world, kanske kan ta i en refactoring
type marketItemInfoMSG struct {
	Resource string `json:"resource"`
	Quantity int    `json:"quantity"`
	Cost     int    `json:"cost"`
	Id       int    `json:"id"`
	Seller   string `json:"seller"`
}

type buyMarketItemMSG struct {
	Seller       string `json:"seller"`
	MarketItemID int    `json:"marketItemID"`
}

type removeMarketItemMSG struct {
	Seller       string `json:"seller"`
	MarketItemID int    `json:"marketItemID"`
}

type ErrorMessage struct {
	IsSuccess bool   `json:"isSuccess"`
	Message   string `json:"message"`
}

type setCitizensMSG struct {
	BuildingType string `json:"buildingType"`
	Citizens     int    `json:"citizens"`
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

		case "chatMessage":
			// Handle chat messages
			jsonBytes, err := json.Marshal(data.Data)
			if err != nil {
				log.Println("marshal error:", err)
				break
			}

			var chatMsg ChatMessage
			err = json.Unmarshal(jsonBytes, &chatMsg)
			if err != nil {
				log.Println("unmarshal error:", err)
				break
			}

			// Broadcast the message to all clients
			outMessage := Message{
				MessageType: "chatMessage",
				Data:        chatMsg,
			}

			outMessageJSON, err := json.Marshal(outMessage)
			if err != nil {
				log.Println("Failed to marshal chat message:", err)
				break
			}

			// Send to all connected clients
			for _, c := range clients {
				err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
				if err != nil {
					log.Println("Write error in chat message to", c.username, ":", err)
					c.conn.Close()
					delete(clients, c.conn)
				}
			}

		case "logout":
			// TODO: ta bort market items från frontend iaf
			// NOTE: eller varför då? kan ju fortfarande köpa dem? fast isånnfall så måste man hämta deras city från databasen
			game.Manager.LogoutPlayer(client.username)
			delete(clients, conn)
			return

		case "build":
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
				delete(clients, client.conn)
			}

		case "setCitizens":
			// TODO: kanske bryta ut till en egen funktion
			jsonBytes, err := json.Marshal(data.Data)
			if err != nil {
				log.Println("marshal error:", err)
				break
			}

			var setCitizens setCitizensMSG
			err = json.Unmarshal(jsonBytes, &setCitizens)
			if err != nil {
				log.Println("unmarshal error:", err)
				break
			}
			fmt.Println("building ", setCitizens.BuildingType)
			fmt.Println("set citizens", setCitizens.Citizens)

			errorMessage := ErrorMessage{IsSuccess: false, Message: "Failed to set citizens"}
			if client.playerCity.SetCitizensBuilding(setCitizens.BuildingType, setCitizens.Citizens) {
				errorMessage = ErrorMessage{IsSuccess: true, Message: "Successfully set citizens"}
			}
			sendErrorMessage(client, errorMessage)

		case "addMarketItem":
			handleAddMarketItem(client, data)

		case "buyMarketItem":
			handleBuyMarketItem(client, data)

		case "removeMarketItem":
			handleRemoveMarketItem(client, data)

		case "sellToSystem":
			handleSellToSystem(client, data)

		default:
			fmt.Println("default, message: ", data.MessageType)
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
	client.username = username
	client.playerCity = game.Manager.LoginPlayer(username)
	clients[conn] = client

	payload := game.Manager.World.GetJsonBootStrap(username) // BootStrap + Status + MarketItems

	out := Message{MessageType: "static_payload", Data: payload}

	raw, err := json.Marshal(out)
	if err != nil { /* handle */
	}

	_ = conn.WriteMessage(websocket.TextMessage, raw)

	// send out all the market items that was stored in database to all clients
	outMarketItems := Message{MessageType: "sendDatabaseMarketItems", Data: payload.MyMarketItems}
	outMarketItemsJSON, err := json.Marshal(outMarketItems)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		return
	}
	for _, c := range clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMarketItemsJSON)
		if err != nil {
			log.Println("Write error in error message", c.username, ":", err)
			c.conn.Close()
			delete(clients, c.conn)
		}
	}
}

type sellToSystemMSG struct {
	Resource string `json:"resource"`
	Quantity int    `json:"quantity"`
}

func handleSellToSystem(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}

	var sellToSystemMSG sellToSystemMSG
	err = json.Unmarshal(jsonBytes, &sellToSystemMSG)
	if err != nil {
		log.Println("unmarshal error:", err)
	}

	error := game.Manager.World.SellToSystem(sellToSystemMSG.Resource, sellToSystemMSG.Quantity, client.playerCity)
	if error != nil {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: error.Error()})
	} else {
		sendErrorMessage(client, ErrorMessage{IsSuccess: true, Message: "Successfully sold to system"})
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
		delete(clients, client.conn)
	}
}

func handleAddMarketItem(client *Client, data Message) {
	// gör detta för att det ska bara säkrare än att typecasta
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}
	fmt.Println(data.Data)

	var marketitem addMarketItemMSG
	err = json.Unmarshal(jsonBytes, &marketitem)
	if err != nil {
		log.Println("unmarshal error:", err)
	}
	resType, err := models.ToResourceType(marketitem.Resource)
	if err != nil {
		log.Println("invalid resource:", err)
	}
	fmt.Println("addMarketItem", marketitem.Resource, marketitem.Quantity, marketitem.Cost)
	success, id := game.Manager.World.AddToMarket(client.username, resType, marketitem.Quantity, marketitem.Cost)
	if !success {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "Failed to add market item"})
		return
	}

	marketItemInfo := marketItemInfoMSG{
		Resource: marketitem.Resource,
		Quantity: marketitem.Quantity,
		Cost:     marketitem.Cost,
		Id:       id,
		Seller:   client.username,
	}

	outMessage := Message{
		MessageType: "responseSellMarketItem",
		Data:        marketItemInfo,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal statusInfo:", err)
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "Failed to marshal outMessage in responseSellMarketItem"})
		return 
	}

	// send out to all clients
	for _, c := range clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
		if err != nil {
			log.Println("Write error in tick to", c.username, ":", err)
			c.conn.Close()
			delete(clients, c.conn)
		}
	}

	sendErrorMessage(client, ErrorMessage{IsSuccess: true, Message: "Successfully added market item"})
}

func handleBuyMarketItem(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}

	var buymarketitem buyMarketItemMSG
	err = json.Unmarshal(jsonBytes, &buymarketitem)
	if err != nil {
		log.Println("unmarshal error:", err)
	}

	error := game.Manager.BuyMarketItem(client.username, buymarketitem.Seller, buymarketitem.MarketItemID)
	if error != nil {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: error.Error()})
	} else {
		outMessage := Message{
			MessageType: "responseBuyMarketItem",
			Data:        buymarketitem,
		}

		outMessageJSON, err := json.Marshal(outMessage)
		if err != nil {
			log.Println("Failed to marshal statusInfo:", err)
			sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "Failed to marshal outMessage in responseBuyMarketItem"})
			return
		}

		sendErrorMessage(client, ErrorMessage{IsSuccess: true, Message: "Successfully bought market item"})
		for _, c := range clients {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if err != nil {
				log.Println("Write error in tick to", c.username, ":", err)
				c.conn.Close()
				delete(clients, c.conn)
			}
		}
	}
}


func handleRemoveMarketItem(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}

	var marketItem removeMarketItemMSG
	err = json.Unmarshal(jsonBytes, &marketItem)
	if err != nil {
		log.Println("unmarshal error:", err)
	}

	if marketItem.Seller != client.username {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "You are not the owner of this market item"})
		return
	}

	error := game.Manager.RemoveMarketItem(marketItem.MarketItemID)
	if error != nil {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: error.Error()})
	} else {
		outMessage := Message {
			MessageType: "responseRemoveMarketItem",
			Data:        marketItem,
		}

		outMessageJSON, err := json.Marshal(outMessage)
		if err != nil {
			log.Println("Failed to marshal statusInfo:", err)
			sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "Failed to marshal outMessage in responseRemoveMarketItem"})
			return
		}

		sendErrorMessage(client, ErrorMessage{IsSuccess: true, Message: "Successfully removed market item"})
		for _, c := range clients {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if err != nil {
				log.Println("Write error in tick to", c.username, ":", err)
				c.conn.Close()
				delete(clients, c.conn)
			}
		}
	}

}
