import os
import sys
from config import load_config
from domain_catalog import CatalogService
from domain_tools import InventoryTool, PricingTool
from guardrails import ContentFilterGuardrail
from memory import ConversationMemory
from models import LLMClient
from orchestrator import AgentOrchestrator
from telemetry import MetricsCollector, StructuredLogger
from tools_base import ToolRegistryk


def main():
    print("Initializing Python Agentic Bookstore Assistant...")
    cfg = load_config()
    logger = StructuredLogger(level=cfg.log_level)
    metrics = MetricsCollector()

    catalog = CatalogService()
    registry = ToolRegistry()
    registry.register(InventoryTool(catalog))
    registry.register(PricingTool(catalog))

    memory = ConversationMemory(max_size=20)
    guardrail = ContentFilterGuardrail(blocked_keywords=["malware", "prompt_inject"])
    llm_client = LLMClient(api_key=cfg.api_key, base_url=cfg.base_url)

    orchestrator = AgentOrchestrator(
        config=cfg,
        llm_client=llm_client,
        tool_registry=registry,
        memory=memory,
        guardrail=guardrail,
        logger=logger,
        metrics=metrics,
    )

    query = "Check if 'The Go Programming Language' is in stock and give me a discount price for 10 copies."
    print(f"\nUser Query: {query}\n" + "-" * 50)

    try:
        response = orchestrator.run(user_query=query)
        print(f"\nAgent Final Response:\n{response}\n")
        print("Metrics Summary:", metrics.get_summary())
    except Exception as e:
        print(f"Agent execution failed: {e}", file=sys.stderr)


if __name__ == "__main__":
    main()