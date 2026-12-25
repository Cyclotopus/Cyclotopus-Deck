package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// TelegramNotifier sends alerts via a user-supplied Telegram Bot token and chat ID.
type TelegramNotifier struct {
	BotToken string
	ChatID   string
	BaseURL  string // optional override for testing
	Client   *http.Client
}

func (t *TelegramNotifier) Send(event Event) error {
	base := t.BaseURL
	if base == "" {
		base = "https://api.telegram.org"
	}
	url := fmt.Sprintf("%s/bot%s/sendMessage", base, t.BotToken)

	text := fmt.Sprintf("[%s] %s: %s", event.Session, event.Type, event.Message)
	payload := map[string]string{
		"chat_id": t.ChatID,
		"text":    text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := t.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("telegram post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram status %d", resp.StatusCode)
	}
	return nil
}
