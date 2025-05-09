package websocket

type Message struct {
	MessageType string      `json:"messageType"`
	Data        interface{} `json:"data"`
}

type NewCitizensMSG struct {
	Count int `json:"count"`
}

/// Chat types
// system
// event
// chat

type ChatMessage struct {
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`// "Global" or username
	Content  string `json:"content"`
}

type addMarketItemMSG struct {
	Resource   string `json:"resource"`
	Quantity   int    `json:"quantity"`
	Cost       int    `json:"cost"`
	HonorLevel int    `json:"honorLevel"`
}

// Denna används för att skicka ut ett market item, all info som behövs
// NOTE: nu finns det en likadan som måste matcha i world, kanske kan ta i en refactoring
type marketItemInfoMSG struct {
	Resource   string `json:"resource"`
	Quantity   int    `json:"quantity"`
	Cost       int    `json:"cost"`
	Id         int    `json:"id"`
	Seller     string `json:"seller"`
	HonorLevel int    `json:"honorLevel"`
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

type SellToSystemMSG struct {
	Resource string `json:"resource"`
	Quantity int    `json:"quantity"`
}
