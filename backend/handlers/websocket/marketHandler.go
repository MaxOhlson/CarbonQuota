package websocket

import (
	"encoding/json"
	"fmt"
	"log"

	"CarbonQuest/gamelogic/game"
	"CarbonQuest/gamelogic/models"

	"github.com/gorilla/websocket"
)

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
	fmt.Println("addMarketItem", marketitem.Resource, marketitem.Quantity, marketitem.Cost, marketitem.HonorLevel)
	success, id := game.Manager.World.AddToMarket(client.username, resType, marketitem.Quantity, marketitem.Cost, marketitem.HonorLevel)
	if !success {
		sendErrorMessage(client, ErrorMessage{IsSuccess: false, Message: "Failed to add market item"})
		return
	}

	marketItemInfo := marketItemInfoMSG{
		Resource:   marketitem.Resource,
		Quantity:   marketitem.Quantity,
		Cost:       marketitem.Cost,
		Id:         id,
		Seller:     client.username,
		HonorLevel: marketitem.HonorLevel,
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
	for _, c := range Clients {
		err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
		if err != nil {
			log.Println("Write error in tick to", c.username, ":", err)
			c.conn.Close()
			delete(Clients, c.conn)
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

	marketItem := game.Manager.World.Market[buymarketitem.MarketItemID]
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
		for _, c := range Clients {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if c.username == buymarketitem.Seller {
				itemName := marketItem.ResourceType.String()
				quantity := marketItem.Quantity
				message := fmt.Sprintf("Sold %d %s to %s for %d", quantity, itemName, client.username, marketItem.Price)
				sendErrorMessage(c, ErrorMessage{IsSuccess: true, Message: message})
			}
			if err != nil {
				log.Println("Write error in tick to", c.username, ":", err)
				c.conn.Close()
				delete(Clients, c.conn)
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
		outMessage := Message{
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
		for _, c := range Clients {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if err != nil {
				log.Println("Write error in tick to", c.username, ":", err)
				c.conn.Close()
				delete(Clients, c.conn)
			}
		}
	}
}

func handleSellToSystem(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
	}

	var sellToSystemMSG SellToSystemMSG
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
