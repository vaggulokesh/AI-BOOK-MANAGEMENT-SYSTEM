package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bookstore-agent/pkg/models"
)

type IntentCategory string

const (
	IntentCatalogQuery IntentCategory = "CATALOG_QUERY"
	IntentOrderManagement IntentCategory = "ORDER_MANAGEMENT"
	IntentShippingSupport IntentCategory = "SHIPPING_SUPPORT"
	IntentGeneralInfo     IntentCategory = "GENERAL_INFO"
)

type RouteResult struct {
	Category   IntentCategory `json:"category"`
	Confidence float64        `json:"confidence"`
	Reasoning  string         `json:"reasoning"`
}

type Router struct {
	llmClient models.LLMClient
	modelName string
}

func NewRouter(client models.LLMClient, modelName string) *Router {
	return &Router{
		llmClient: client,
		modelName: modelName,
	}
}

func (r *Router) ClassifyIntent(ctx context.Context, userInput string) (*RouteResult, error) {
	prompt := fmt.Sprintf(`Classify the intent of the following user request into exactly one category:
- CATALOG_QUERY (book availability, pricing, recommendations, reviews)
- ORDER_MANAGEMENT (order status, cancellations, returns)
- SHIPPING_SUPPORT (delivery estimates, tracking, shipping rates)
- GENERAL_INFO (store hours, policies, general chat)

User Request: "%s"

Output JSON strictly:
{
  "category": "CATALOG_QUERY",
  "confidence": 0.98,
  "reasoning": "User is asking for book stock and bulk price quotes."
}`, userInput)

	req := models.ChatCompletionRequest{
		Model: r.modelName,
		Messages: []models.Message{
			{Role: "system", Content: "You are a fast intent classification router. Respond in raw JSON."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.0,
	}

	resp, err := r.llmClient.Generate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("routing failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("empty routing response")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimSuffix(content, "```")

	var result RouteResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal route response: %w", err)
	}

	return &result, nil
}