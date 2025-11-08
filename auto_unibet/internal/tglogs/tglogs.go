package tglogs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	BOT_TOKEN = "***"
)

var (
	USERS = []int64{}
)

func LogToTG(message string) {
	for _, user := range USERS {
		sendMessage(user, message)
	}
}

func sendMessage(chat_id int64, message string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", BOT_TOKEN)

	payload := map[string]interface{}{
		"chat_id": chat_id,
		"text":    message,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("[ERROR] Failed to marshal payload: %v\n", err)
		return
	}

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewBuffer(payloadBytes),
	)
	if err != nil {
		fmt.Printf("[ERROR] Failed to create request: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[ERROR] Failed to send message: %v\n", err)
		return
	}
	defer resp.Body.Close()
}
