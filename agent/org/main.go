package agent

import (
	"context"
	"fmt"

	"bookstore-agent/pkg/config"
	"bookstore-agent/pkg/models"
	"bookstore-agent/pkg/telemetry"
)

type AgentOrchestrator struct {
	cfg        *config.Config
	llmClient  models.LLMClient
	registry   *ToolRegistry
	memory     *ConversationMemory
	guardrails Guardrail
	logger     *telemetry.Logger
}

func NewAgentOrchestrator(
	cfg *config.Config,
	client models.LLMClient,
	registry *ToolRegistry,
	memory *ConversationMemory,
	guardrails Guardrail,
	logger *telemetry.Logger,
) *AgentOrchestrator {
	return &AgentOrchestrator{
		cfg:        cfg,
		llmClient:  client,
		registry:   registry,
		memory:     memory,
		guardrails: guardrails,
		logger:     logger,
	}
}

func (a *AgentOrchestrator) Run(ctx context.Context, userQuery string) (string, error) {
	if err := a.guardrails.ValidateInput(ctx, userQuery); err != nil {
		return "", fmt.Errorf("input guardrail block: %w", err)
	}

	a.memory.Add(models.Message{Role: "user", Content: userQuery}, nil)
	a.logger.Info(ctx, "Agent processing started", map[string]interface{}{"query": userQuery})

	for i := 0; i < a.cfg.MaxIterations; i++ {
		messages := a.memory.GetMessages()
		tools := a.registry.GetDefinitions()

		req := models.ChatCompletionRequest{
			Model:       a.cfg.ModelName,
			Messages:    messages,
			Tools:       tools,
			Temperature: a.cfg.Temperature,
		}

		resp, err := a.llmClient.Generate(ctx, req)
		if err != nil {
			return "", fmt.Errorf("llm call failed: %w", err)
		}

		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("received empty choices from LLM")
		}

		msg := resp.Choices[0].Message
		a.memory.Add(msg, nil)

		if len(msg.ToolCalls) == 0 {
			if err := a.guardrails.ValidateOutput(ctx, msg.Content); err != nil {
				return "", fmt.Errorf("output guardrail block: %w", err)
			}
			a.logger.Info(ctx, "Agent resolved query successfully", map[string]interface{}{"iterations": i + 1})
			return msg.Content, nil
		}

		for _, toolCall := range msg.ToolCalls {
			a.logger.Info(ctx, "Executing tool", map[string]interface{}{
				"tool": toolCall.Function.Name,
				"args": toolCall.Function.Arguments,
			})

			tool, err := a.registry.Get(toolCall.Function.Name)
			var toolResult string
			if err != nil {
				toolResult = fmt.Sprintf("Error: tool %s not found", toolCall.Function.Name)
			} else {
				res, err := tool.Execute(ctx, toolCall.Function.Arguments)
				if err != nil {
					toolResult = fmt.Sprintf("Error executing tool: %v", err)
				} else {
					toolResult = res
				}
			}

			a.memory.Add(models.Message{
				Role:       "tool",
				Content:    toolResult,
				ToolCallID: toolCall.ID,
			}, nil)
		}
	}

	return "", fmt.Errorf("agent reached max loop limit of %d iterations without final answer", a.cfg.MaxIterations)
}