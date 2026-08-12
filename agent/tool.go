package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"bookstore-agent/pkg/bookstore"
)

type InventoryTool struct {
	catalog *bookstore.CatalogService
}

func NewInventoryTool(catalog *bookstore.CatalogService) *InventoryTool {
	return &InventoryTool{catalog: catalog}
}

func (t *InventoryTool) Name() string {
	return "check_inventory"
}

func (t *InventoryTool) Description() string {
	return "Search bookstore catalog or check stock level by title or ISBN."
}

func (t *InventoryTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Book title, author, or genre search string",
			},
			"isbn": map[string]interface{}{
				"type":        "string",
				"description": "Optional exact ISBN check",
			},
		},
		"required": []string{"query"},
	}
}

type inventoryArgs struct {
	Query string `json:"query"`
	ISBN  string `json:"isbn"`
}

func (t *InventoryTool) Execute(ctx context.Context, args string) (string, error) {
	var input inventoryArgs
	if err := json.Unmarshal([]byte(args), &input); err != nil {
		return "", fmt.Errorf("invalid inventory args: %w", err)
	}

	if input.ISBN != "" {
		book, err := t.catalog.GetBookByISBN(input.ISBN)
		if err != nil {
			return "", err
		}
		data, _ := json.Marshal(book)
		return string(data), nil
	}

	results := t.catalog.SearchBooks(input.Query)
	data, err := json.Marshal(results)
	if err != nil {
		return "", err
	}

	return string(data), nil
}