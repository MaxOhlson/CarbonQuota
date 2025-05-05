package websocket

import (
	"github.com/gorilla/websocket"
	"CarbonQuest/gamelogic/models"
)

type Client struct {
	conn       *websocket.Conn
	username   string
	playerCity *models.City
}

var Clients = make(map[*websocket.Conn]*Client)
