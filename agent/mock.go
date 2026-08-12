package models

import (
	"context"
	"fmt"
	"sync"
)

type MockLLMClient struct {
	mu           sync.Mutex
	Responses    map[string]ChatCompletionResponse
	DefaultReply string
	CallCount    int
}

func NewMockLLMClient() *MockLLMClient {
	return &MockLLMClient{
		Responses:    make(map[string]ChatCompletionResponse),
		DefaultReply: "This is a mock LLM response for testing purposes.",
	}
}

func (m *MockLLMClient) RegisterResponse(promptTrigger string, response ChatCompletionResponse) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Responses[promptTrigger] = response
}

func (m *MockLLMClient) Generate(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	m.mu.Lock()
	m.CallCount++
	m.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if len(req.Messages) > 0 {
		lastMsg := req.Messages[len(req.Messages)-1].Content
		m.mu.Lock()
		resp, exists := m.Responses[lastMsg]
		m.mu.Unlock()

		if exists {
			return &resp, nil
		}
	}

	return &ChatCompletionResponse{
		ID: "mock-resp-001",
		Choices: []Choice{
			{
				Index: 0,
				Message: Message{
					Role:    "assistant",
					Content: m.DefaultReply,
				},
				FinishReason: "stop",
			},
		},
		Usage: Usage{
			PromptTokens:     50,
			CompletionTokens: 20,
			TotalTokens:      70,
		},
	}, nil
}

func (m *MockLLMClient) GetCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.CallCount
}