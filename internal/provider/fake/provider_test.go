package fake_test

import (
	"context"
	"testing"

	"github.com/GustavoDMS/ai-gateway/internal/gateway"
	"github.com/GustavoDMS/ai-gateway/internal/provider/fake"
)

func TestProviderChatReturnsFakeResponse(t *testing.T) {
	var provider gateway.Provider = fake.Provider{}

	resp, err := provider.Chat(context.Background(), gateway.ChatRequest{
		Model: "fake-model",
		Messages: []gateway.Message{
			{
				Role:    gateway.RoleUser,
				Content: "Hello",
			},
		},
	})

	if err != nil {
		t.Fatalf("Chat returned error %v", err)
	}
	if resp.Model != "fake-model" {
		t.Errorf("Model = %q, want %q", resp.Model, "fake-model")
	}
	if resp.Message.Role != gateway.RoleAssistant {
		t.Errorf("Message.Role = %q, want %q", resp.Message.Role, gateway.RoleAssistant)
	}
	if resp.Message.Content != "Hello from the fake provider." {
		t.Errorf("Message.Content = %q, want %q", resp.Message.Content, "Hello from the fake provider.")
	}

}
