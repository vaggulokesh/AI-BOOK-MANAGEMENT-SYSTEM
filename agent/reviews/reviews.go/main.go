package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"bookstore-agent/config"
	"bookstore-agent/pkg/agent"
	"bookstore-agent/pkg/bookstore"
	"bookstore-agent/pkg/models"
	"bookstore-agent/pkg/telemetry"
	"bookstore-agent/pkg/tools"
)

type Server struct {
	orchestrator *agent.AgentOrchestrator
	router       *agent.Router
	evaluator    *agent.LLMEvaluator
	logger       *telemetry.Logger
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Response  string `json:"response"`
	Category  string `json:"category,omitempty"`
	Status    string `json:"status"`
}

func main() {
	logger := telemetry.NewLogger(os.Stdout, telemetry.LevelInfo)
	cfg := config.DefaultConfig()

	// Services
	catalogSvc := bookstore.NewCatalogService()
	orderSvc := bookstore.NewOrderService(catalogSvc)
	reviewSvc := bookstore.NewReviewService()
	shippingSvc := bookstore.NewShippingService()

	// LLM Client
	llmClient := models.NewOpenAIClient(cfg.APIKey, cfg.BaseURL, cfg.Timeout)

	// Tool Registry
	registry := agent.NewToolRegistry()
	_ = registry.Register(tools.NewInventoryTool(catalogSvc))
	_ = registry.Register(tools.NewRecommendationTool(catalogSvc))
	_ = registry.Register(tools.NewDynamicPricingTool(catalogSvc))
	_ = registry.Register(tools.NewCustomerTool(orderSvc))
	_ = registry.Register(tools.NewBookReviewTool(reviewSvc))
	_ = registry.Register(tools.NewShippingTool(shippingSvc))

	memory := agent.NewConversationMemory(30)
	guardrails := agent.NewContentFilterGuardrail([]string{"exploit", "hack"})

	orchestrator := agent.NewAgentOrchestrator(cfg, llmClient, registry, memory, guardrails, logger)
	router := agent.NewRouter(llmClient, cfg.ModelName)
	evaluator := agent.NewLLMEvaluator(llmClient, cfg.ModelName)

	server := &Server{
		orchestrator: orchestrator,
		router:       router,
		evaluator:    evaluator,
		logger:       logger,
	}

	http.HandleFunc("/v1/chat", server.handleChat)
	http.HandleFunc("/health", server.handleHealth)

	port := ":8080"
	logger.Info(context.Background(), fmt.Sprintf("Server listening on port %s", port), nil)
	if err := http.ListenAndServe(port, nil); err != nil {
		logger.Error(context.Background(), "Server error", map[string]interface{}{"error": err.Error()})
	}
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	route, err := s.router.ClassifyIntent(ctx, req.Message)
	category := "UNKNOWN"
	if err == nil {
		category = string(route.Category)
	}

	agentResp, err := s.orchestrator.Run(ctx, req.Message)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ChatResponse{
			Response: fmt.Sprintf("Error processing query: %v", err),
			Status:   "ERROR",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ChatResponse{
		Response: agentResp,
		Category: category,
		Status:   "SUCCESS",
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}