import json
from http.server import BaseHTTPRequestHandler, HTTPServer
from config import load_config
from domain_catalog import CatalogService
from domain_tools import InventoryTool, PricingTool
from guardrails import ContentFilterGuardrail
from memory import ConversationMemory
from models import LLMClient
from orchestrator import AgentOrchestrator
from telemetry import MetricsCollector, StructuredLogger
from tools_base import ToolRegistry


class AgentRequestHandler(BaseHTTPRequestHandler):
    orchestrator: AgentOrchestrator = None

    def do_POST(self):
        if self.path == "/v1/chat":
            content_length = int(self.headers.get("Content-Length", 0))
            body = self.rfile.read(content_length).decode("utf-8")
            data = json.loads(body)

            try:
                response_text = self.orchestrator.run(data.get("message", ""))
                self._send_json(200, {"status": "SUCCESS", "response": response_text})
            except Exception as e:
                self._send_json(500, {"status": "ERROR", "error": str(e)})
        else:
            self._send_json(404, {"error": "Not Found"})

    def _send_json(self, status: int, payload: dict):
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(payload).encode("utf-8"))


def run_server(port: int = 8080):
    cfg = load_config()
    logger = StructuredLogger()
    metrics = MetricsCollector()
    catalog = CatalogService()
    llm = LLMClient(cfg.api_key, cfg.base_url)

    registry = ToolRegistry()
    registry.register(InventoryTool(catalog))
    registry.register(PricingTool(catalog))

    memory = ConversationMemory()
    guardrail = ContentFilterGuardrail(["exploit", "malware"])

    handler_cls = AgentRequestHandler
    handler_cls.orchestrator = AgentOrchestrator(
        cfg, llm, registry, memory, guardrail, logger, metrics
    )

    server = HTTPServer(("0.0.0.0", port), handler_cls)
    print(f"Server starting on http://0.0.0.0:{port}")
    server.serve_forever()


if __name__ == "__main__":
    run_server()