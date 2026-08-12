package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"bookstore-agent/pkg/bookstore"
)

type RecommendationTool struct {
	catalog *bookstore.CatalogService
}

func NewRecommendationTool(catalog *bookstore.CatalogService) *RecommendationTool {
	return &RecommendationTool{catalog: catalog}
}

func (t *RecommendationTool) Name() string {
	return "recommend_books"
}

func (t *RecommendationTool) Description() string {
	return "Get personalized book recommendations based on user preference or genre."
}

func (t *RecommendationTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"genre": map[string]interface{}{
				"type":        "string",
				"description": "Target genre (e.g. Technical, Architecture)",
			},
			"max_price": map[string]interface{}{
				"type":        "number",
				"description": "Maximum budget for recommendations",
			},
		},
		"required": []string{"genre"},
	}
}

type recArgs struct {
	Genre    string  `json:"genre"`
	MaxPrice float64 `json:"max_price"`
}

func (t *RecommendationTool) Execute(ctx context.Context, args string) (string, error) {
	var input recArgs
	if err := json.Unmarshal([]byte(args), &input); err != nil {
		return "", fmt.Errorf("invalid recommendation parameters: %w", err)
	}

	all := t.catalog.SearchBooks(input.Genre)
	var filtered []*bookstore.Book

	for _, b := range all {
		if input.MaxPrice <= 0 || b.Price <= input.MaxPrice {
			filtered = append(filtered, b)
		}
	}

	data, err := json.Marshal(filtered)
	if err != nil {
		return "", err
	}

	return string(data), nil
}