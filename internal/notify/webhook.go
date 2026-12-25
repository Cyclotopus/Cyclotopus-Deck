package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Event represents a notification payload for agent state changes or approval requests.
type Event struct {
	Session    string `json:"session"`
	Agent      string `json:"agent"`
	Type       string `json:"type"` // approval_required | error | completed
	Message    string `json:"message"`
	ApprovalID string `json:"approval_id,omitempty"`
}

// Notifier sends an Event to a configured BYO channel.
type Notifier interface {
	Send(event Event) error
}

var defaultClient = &http.Client{Timeout: 5 * time.Second}

// WebhookNotifier posts JSON events to a generic HTTP webhook URL.
type WebhookNotifier struct {
	URL    string
	Client *http.Client
}

func (w *WebhookNotifier) Send(event Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	client := w.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Post(w.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("webhook post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}
