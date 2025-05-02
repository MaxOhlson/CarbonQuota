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

type addMarketItemMSG struct {
	Resource string `json:"resource"`
	Quanity  int    `json:"quanity"`
	Cost     int    `json:"cost"`
}

// Denna används för att skicka ut ett market item, all info som behövs
type marketItemInfoMSG struct {
	Resource string `json:"resource"`
	Quanity  int    `json:"quanity"`
	Cost     int    `json:"cost"`
	Id       int    `json:"id"`
	Seller   string `json:"seller"`
}

type BuyMarketItemMSG struct {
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

		case "logout":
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
			errorMessage := ErrorMessage{IsSuccess: false, Message: "Failed to add market item"}
			if handleAddMarketItem(client, data) {
				errorMessage = ErrorMessage{IsSuccess: true, Message: "Successfully added market item"}
			}
			sendErrorMessage(client, errorMessage)

		case "BuyMarketItem":
			handleBuyMarketItem(client, data)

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

func handleJoin(conn *websocket.Conn, data Message) {
	usrname := data.Data.(string)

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
		log.Println("Write error in tick to", client.username, ":", err)
		client.conn.Close()
		delete(clients, client.conn)
	}
}

func handleAddMarketItem(client *Client, data Message) bool {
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
	fmt.Println("addMarketItem", marketitem.Resource, marketitem.Quanity, marketitem.Cost)
	// TODO: skicka ut marketitem till alla spelare, beroende på om user är en själv så lägger man det på olika ställen
	return client.playerCity.AddToMarket(resType, marketitem.Quanity, marketitem.Cost)
}

func handleBuyMarketItem(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}

	var buymarketitem BuyMarketItemMSG
	err = json.Unmarshal(jsonBytes, &buymarketitem)
	if err != nil {
		log.Println("unmarshal error:", err)
	}
	game.Manager.BuyMarketItem(client.username, buymarketitem.Seller, buymarketitem.MarketItemID)
}
