package websocket

import (
	"github.com/gorilla/websocket"
	"CarbonQuest/gamelogic/models"
	"github.com/openai/openai-go"
)

type Client struct {
	conn       *websocket.Conn
	username   string
	playerCity *models.City
	AIMessages []openai.ChatCompletionMessageParamUnion
}

var Clients = make(map[*websocket.Conn]*Client)
