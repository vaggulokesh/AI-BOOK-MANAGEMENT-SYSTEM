package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bookstore-agent/pkg/models"
)

type EvaluationResult struct {
	IsAccurate   bool     `json:"is_accurate"`
	IsComplete   bool     `json:"is_complete"`
	HasHallucination bool `json:"has_hallucination"`
	Score        float64  `json:"score"` // 0.0 to 1.0
	Feedback     string   `json:"feedback"`
}

type Evaluator interface {
	Evaluate(ctx context.Context, query, contextData, response string) (*EvaluationResult, error)
}

type LLMEvaluator struct {
	llmClient models.LLMClient
	modelName string
}

func NewLLMEvaluator(client models.LLMClient, modelName string) *LLMEvaluator {
	return &LLMEvaluator{
		llmClient: client,
		modelName: modelName,
	}
}

func (e *LLMEvaluator) Evaluate(ctx context.Context, query, contextData, response string) (*EvaluationResult, error) {
	prompt := fmt.Sprintf(`You are an AI quality assurance evaluator. Assess the quality of the agent's response given the original query and the retrieved context.

User Query: %s
Retrieved Tool Context: %s
Agent Response: %s

Evaluate the response on accuracy, completeness, and lack of hallucination. Output strictly raw JSON format:
{
  "is_accurate": true,
  "is_complete": true,
  "has_hallucination": false,
  "score": 0.95,
  "feedback": "Clear explanation with accurate pricing calculations."
}`, query, contextData, response)

	req := models.ChatCompletionRequest{
		Model: e.modelName,
		Messages: []models.Message{
			{Role: "system", Content: "You are a precise evaluation assistant. Return JSON only."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.0,
	}

	resp, err := e.llmClient.Generate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("evaluator generation failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from evaluator LLM")
	}

	rawJSON := resp.Choices[0].Message.Content
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
	rawJSON = strings.TrimSuffix(rawJSON, "```")
	rawJSON = strings.TrimSpace(rawJSON)

	var result EvaluationResult
	if err := json.Unmarshal([]byte(rawJSON), &result); err != nil {
		return nil, fmt.Errorf("failed to parse evaluation JSON: %w", err)
	}

	return &result, nil
}