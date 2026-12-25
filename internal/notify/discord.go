package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// DiscordNotifier sends alerts to a user-supplied Discord webhook URL.
type DiscordNotifier struct {
	WebhookURL string
	Client     *http.Client
}

func (d *DiscordNotifier) Send(event Event) error {
	payload := map[string]string{
		"content": fmt.Sprintf("**[%s]** `%s`: %s", event.Session, event.Type, event.Message),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := d.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Post(d.WebhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("discord post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("discord status %d", resp.StatusCode)
	}
	return nil
}
