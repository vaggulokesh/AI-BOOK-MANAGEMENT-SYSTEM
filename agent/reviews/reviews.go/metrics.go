package telemetry

import (
	"sync"
	"sync/atomic"
	"time"
)

type MetricsCollector struct {
	totalPromptTokens     int64
	totalCompletionTokens int64
	totalToolCalls        int64
	totalAgentLoops       int64

	mu            sync.RWMutex
	toolUsage     map[string]int64
	latencyBuffer []time.Duration
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		toolUsage: make(map[string]int64),
	}
}

func (m *MetricsCollector) RecordTokens(prompt, completion int) {
	atomic.AddInt64(&m.totalPromptTokens, int64(prompt))
	atomic.AddInt64(&m.totalCompletionTokens, int64(completion))
}

func (m *MetricsCollector) RecordToolExecution(toolName string, duration time.Duration) {
	atomic.AddInt64(&m.totalToolCalls, 1)

	m.mu.Lock()
	defer m.mu.Unlock()
	m.toolUsage[toolName]++
	m.latencyBuffer = append(m.latencyBuffer, duration)
}

func (m *MetricsCollector) RecordLoop() {
	atomic.AddInt64(&m.totalAgentLoops, 1)
}

type MetricsSnapshot struct {
	PromptTokens     int64            `json:"prompt_tokens"`
	CompletionTokens int64            `json:"completion_tokens"`
	TotalTokens      int64            `json:"total_tokens"`
	ToolCalls        int64            `json:"total_tool_calls"`
	AgentLoops       int64            `json:"total_agent_loops"`
	ToolBreakdown    map[string]int64 `json:"tool_breakdown"`
	AverageLatencyMs float64          `json:"average_latency_ms"`
}

func (m *MetricsCollector) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	pTokens := atomic.LoadInt64(&m.totalPromptTokens)
	cTokens := atomic.LoadInt64(&m.totalCompletionTokens)

	breakdownCopy := make(map[string]int64)
	for k, v := range m.toolUsage {
		breakdownCopy[k] = v
	}

	var totalLatency time.Duration
	for _, l := range m.latencyBuffer {
		totalLatency += l
	}

	avgMs := 0.0
	if len(m.latencyBuffer) > 0 {
		avgMs = float64(totalLatency.Milliseconds()) / float64(len(m.latencyBuffer))
	}

	return MetricsSnapshot{
		PromptTokens:     pTokens,
		CompletionTokens: cTokens,
		TotalTokens:      pTokens + cTokens,
		ToolCalls:        atomic.LoadInt64(&m.totalToolCalls),
		AgentLoops:       atomic.LoadInt64(&m.totalAgentLoops),
		ToolBreakdown:    breakdownCopy,
		AverageLatencyMs: avgMs,
	}
}