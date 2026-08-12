package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"bookstore-agent/pkg/bookstore"
)

type CustomerTool struct {
	orders *bookstore.OrderService
}

func NewCustomerTool(orders *bookstore.OrderService) *CustomerTool {
	return &CustomerTool{orders: orders}
}

func (t *CustomerTool) Name() string {
	return "check_order_status"
}

func (t *CustomerTool) Description() string {
	return "Fetch customer order information by Order ID."
}

func (t *CustomerTool) Schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"order_id": map[string]interface{}{
				"type":        "string",
				"description": "Unique Order ID string",
			},
		},
		"required": []string{"order_id"},
	}
}

type customerArgs struct {
	OrderID string `json:"order_id"`
}

func (t *CustomerTool) Execute(ctx context.Context, args string) (string, error) {
	var input customerArgs
	if err := json.Unmarshal([]byte(args), &input); err != nil {
		return "", fmt.Errorf("invalid customer args: %w", err)
	}

	order, err := t.orders.GetOrder(input.OrderID)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(order)
	if err != nil {
		return "", err
	}

	return string(data), nil
}