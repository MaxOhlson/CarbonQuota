package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/gorilla/websocket"
	"github.com/openai/openai-go"
)

func handleChat(client *Client, data Message) {
	jsonBytes, err := json.Marshal(data.Data)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	var chatMessage ChatMessage
	err = json.Unmarshal(jsonBytes, &chatMessage)
	if err != nil {
		log.Println("unmarshal error:", err)
		return
	}
	fmt.Println("Chat message received:", chatMessage)

	if chatMessage.Sender != client.username {
		log.Printf("Sender (%v) does not match client username (%v)\n", chatMessage.Sender, client.username)
		return
	}


	SendChatMessage(chatMessage.Sender, chatMessage.Receiver, chatMessage.Content)

	if chatMessage.Receiver == "Ai-buddy" {
		SendAiChatMessage(client, chatMessage.Sender, chatMessage.Content)
	}
}


func SendAiChatMessage(client *Client, sender string, content string) {
	client.AIMessages = append(client.AIMessages, openai.UserMessage(content))
	chatCompletion, err := AiClient.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: client.AIMessages,
		Model: "deepseek-chat",
	})
	if err != nil {
		panic(err.Error())
	}
	response := chatCompletion.Choices[0].Message.Content
	client.AIMessages = append(client.AIMessages, openai.AssistantMessage(response))
	SendChatMessage("Ai-buddy", sender, response)
}

func SendChatMessage(sender string, receiver string, content string) {
	chatMessage := ChatMessage{
		Sender:   sender,
		Receiver: receiver,
		Content:  content,
	}

	outMessage := Message{
		MessageType: "chatMessage",
		Data:        chatMessage,
	}

	outMessageJSON, err := json.Marshal(outMessage)
	if err != nil {
		log.Println("Failed to marshal chat message:", err)
		return
	}

	// Send to all/receiver
	for _, c := range Clients {
		// Global: skicka till alla
		// Annars: skicka till sender och receiver
		if chatMessage.Receiver == "Global" || c.username == chatMessage.Sender || c.username == chatMessage.Receiver {
			err = c.conn.WriteMessage(websocket.TextMessage, outMessageJSON)
			if err != nil {
				log.Println("Write error in chat message to", c.username, ":", err)
				c.conn.Close()
				delete(Clients, c.conn)
			}
		}
	}
}
