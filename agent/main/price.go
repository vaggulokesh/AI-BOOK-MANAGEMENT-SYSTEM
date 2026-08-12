package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"bookstore-agent/pkg/bookstore"
)

type DynamicPricingTool struct {
	catalog *bookstore.CatalogService
}

func NewDynamicPricingTool(catalog *bookstore.CatalogService) *DynamicPricingTool {
	return &DynamicPricingTool{catalog: catalog}
}

func (t *DynamicPricingTool) Name() string {
	return "calculate_discount"
}

func (t *DynamicPricingTool) Description() string {
	return "Calculate bulk discount rate and final order quote."
}

func (t *DynamicPricingTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"isbn": map[string]interface{}{
				"type":        "string",
				"description": "Book ISBN",
			},
			"quantity": map[string]interface{}{
				"type":        "integer",
				"description": "Quantity requested",
			},
		},
		"required": []string{"isbn", "quantity"},
	}
}

type pricingArgs struct {
	ISBN     string `json:"isbn"`
	Quantity int    `json:"quantity"`
}

func (t *DynamicPricingTool) Execute(ctx context.Context, args string) (string, error) {
	var input pricingArgs
	if err := json.Unmarshal([]byte(args), &input); err != nil {
		return "", fmt.Errorf("invalid pricing args: %w", err)
	}

	book, err := t.catalog.GetBookByISBN(input.ISBN)
	if err != nil {
		return "", err
	}

	discountRatio := 0.0
	if input.Quantity >= 10 {
		discountRatio = 0.15
	} else if input.Quantity >= 5 {
		discountRatio = 0.05
	}

	unitPrice := book.Price * (1.0 - discountRatio)
	totalPrice := unitPrice * float64(input.Quantity)

	resp := map[string]interface{}{
		"isbn":          book.ISBN,
		"original_price": book.Price,
		"discount":       fmt.Sprintf("%.0f%%", discountRatio*100),
		"final_unit":     unitPrice,
		"total_quote":    totalPrice,
	}

	data, _ := json.Marshal(resp)
	return string(data), nil
}