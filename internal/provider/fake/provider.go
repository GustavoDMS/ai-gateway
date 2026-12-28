package fake

import (
	"context"

	"github.com/GustavoDMS/ai-gateway/internal/gateway"
)

type Provider struct{}

func (Provider) Name() string {
	return "fake"
}

func (Provider) Chat(ctx context.Context, req gateway.ChatRequest) (gateway.ChatResponse, error) {
	return gateway.ChatResponse{
		ID:    "fake-1",
		Model: req.Model,
		Message: gateway.Message{
			Role:    gateway.RoleAssistant,
			Content: "Hello from the fake provider.",
		},
		Usage: gateway.Usage{},
	}, nil
}
