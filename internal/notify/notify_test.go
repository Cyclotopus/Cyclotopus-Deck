package notify

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotifiers_HTTP(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ev := Event{Session: "ag-app-claude", Agent: "claude-code", Type: "approval_required", Message: "Proceed?"}

	if err := (&WebhookNotifier{URL: srv.URL, Client: srv.Client()}).Send(ev); err != nil {
		t.Fatalf("WebhookNotifier failed: %v", err)
	}
	if err := (&DiscordNotifier{WebhookURL: srv.URL, Client: srv.Client()}).Send(ev); err != nil {
		t.Fatalf("DiscordNotifier failed: %v", err)
	}
	if err := (&TelegramNotifier{BotToken: "tok", ChatID: "123", BaseURL: srv.URL, Client: srv.Client()}).Send(ev); err != nil {
		t.Fatalf("TelegramNotifier failed: %v", err)
	}
	if err := (&NtfyNotifier{ServerURL: srv.URL, Topic: "agent-room", Client: srv.Client()}).Send(ev); err != nil {
		t.Fatalf("NtfyNotifier failed: %v", err)
	}

	if hits != 4 {
		t.Errorf("expected 4 HTTP hits, got %d", hits)
	}
}
