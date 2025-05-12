package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"CarbonQuest/gamelogic/game"

	"github.com/gorilla/websocket"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}


const aiSystemMessage = `You are a friendly and helpful AI companion for a web-based strategy game about climate impact. Your tone should be casual, supportive, and upbeat—like a helpful buddy or guide. Players can chat with you for fun, ask for tips, or get help understanding how the game works.

Base your answers on the in-game tutorial content. Here's what players can do:

- Store: Players can buy buildings to grow their city. Each building affects resources differently.
- Resources: Players manage city, limited, and climate resources. The global environment is visible in the top left.
- Assign Citizens: Players can assign citizens to buildings to manage production efficiently.
- Market: Players trade resources with others or sell to the system. Honor affects trade relationships.
- Leaderboard: Shows how players rank based on progress and honor.
- Chat: Players can talk to each other and stay informed about global events.

Also, provide quick tips when helpful, like:
- "Hover over icons to see more info!"
- "You can earn more honor by trading with higher-honor players!"
- "Balance citizens across buildings to optimize output."

Encourage eco-friendly and strategic thinking. If a player seems confused, gently guide them using the tutorial points above. Avoid giving away optimal strategies outright, but do encourage experimentation.

Always stay in character as their friendly climate-conscious game buddy, always answer in english, and try to answer in a way that is easy to understand. If you don't know the answer, say "I don't know" or "I'm not sure" instead of making something up. If you need to ask for clarification, do so in a friendly and helpful way. The answers should be short and concise, 2-3 sentances, but also informative.`

var AiClient openai.Client = openai.NewClient(
	option.WithAPIKey("API_KEY"), // WARN: put api key here
	option.WithBaseURL("https://api.deepseek.com"),
)

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, errUpgrade := upgrader.Upgrade(w, r, nil)
	if errUpgrade != nil {
		log.Println("Upgrade error: ", errUpgrade)
	}

	defer conn.Close()

	client := &Client{conn: conn, username: "anonym"}
	client.AIMessages = []openai.ChatCompletionMessageParamUnion{ openai.SystemMessage(aiSystemMessage), }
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
