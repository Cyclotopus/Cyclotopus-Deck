package notify

import (
	"fmt"
	"net/http"
	"strings"
)

// NtfyNotifier sends push alerts to an ntfy.sh (or self-hosted ntfy) topic.
type NtfyNotifier struct {
	ServerURL string // defaults to https://ntfy.sh
	Topic     string
	Client    *http.Client
}

func (n *NtfyNotifier) Send(event Event) error {
	server := strings.TrimRight(n.ServerURL, "/")
	if server == "" {
		server = "https://ntfy.sh"
	}
	url := fmt.Sprintf("%s/%s", server, n.Topic)

	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(event.Message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", fmt.Sprintf("%s (%s)", event.Session, event.Type))

	client := n.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ntfy post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy status %d", resp.StatusCode)
	}
	return nil
}
