package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"bookstore-agent/pkg/bookstore"
)

type BookReviewTool struct {
	reviews *bookstore.ReviewService
}

func NewBookReviewTool(reviews *bookstore.ReviewService) *BookReviewTool {
	return &BookReviewTool{reviews: reviews}
}

func (t *BookReviewTool) Name() string {
	return "get_book_reviews"
}

func (t *BookReviewTool) Description() string {
	return "Fetch customer ratings, reviews, and feedback summaries for a specific book ISBN."
}

func (t *BookReviewTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"isbn": map[string]interface{}{
				"type":        "string",
				"description": "Book ISBN number to query reviews for",
			},
		},
		"required": []string{"isbn"},
	}
}

type reviewArgs struct {
	ISBN string `json:"isbn"`
}

func (t *BookReviewTool) Execute(ctx context.Context, args string) (string, error) {
	var input reviewArgs
	if err := json.Unmarshal([]byte(args), &input); err != nil {
		return "", fmt.Errorf("invalid review tool args: %w", err)
	}

	summary, err := t.reviews.GetReviewsForISBN(input.ISBN)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(summary)
	if err != nil {
		return "", fmt.Errorf("failed to encode review summary: %w", err)
	}

	return string(data), nil
}