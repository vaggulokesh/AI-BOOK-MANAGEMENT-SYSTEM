import json
import logging
import sys
import time
from typing import Any, Dict, List, Optional


class StructuredLogger:

    def __init__(self, name: str = "agent_logger", level: str = "INFO"):
        self.logger = logging.getLogger(name)
        self.logger.setLevel(getattr(logging, level.upper(), logging.INFO))
        handler = logging.StreamHandler(sys.stdout)
        handler.setFormatter(logging.Formatter("%(message)s"))
        if not self.logger.handlers:
            self.logger.addHandler(handler)

    def _log(
        self,
        level: str,
        msg: str,
        trace_id: Optional[str] = None,
        fields: Optional[Dict[str, Any]] = None,
    ):
        entry = {
            "timestamp": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "level": level,
            "message": msg,
            "trace_id": trace_id,
            "fields": fields or {},
        }
        self.logger.info(json.dumps(entry))

    def info(
        self,
        msg: str,
        trace_id: Optional[str] = None,
        fields: Optional[Dict[str, Any]] = None,
    ):
        self._log("INFO", msg, trace_id, fields)

    def error(
        self,
        msg: str,
        trace_id: Optional[str] = None,
        fields: Optional[Dict[str, Any]] = None,
    ):
        self._log("ERROR", msg, trace_id, fields)


class MetricsCollector:

    def __init__(self):
        self.total_prompt_tokens: int = 0
        self.total_completion_tokens: int = 0
        self.total_tool_calls: int = 0
        self.tool_breakdown: Dict[str, int] = {}
        self.latencies: List[float] = []

    def record_tokens(self, prompt: int, completion: int):
        self.total_prompt_tokens += prompt
        self.total_completion_tokens += completion

    def record_tool_call(self, tool_name: str, duration: float):
        self.total_tool_calls += 1
        self.tool_breakdown[tool_name] = (
            self.tool_breakdown.get(tool_name, 0) + 1
        )
        self.latencies.append(duration)

    def get_summary(self) -> Dict[str, Any]:
        avg_latency = (
            sum(self.latencies) / len(self.latencies) if self.latencies else 0.0
        )
        return {
            "prompt_tokens": self.total_prompt_tokens,
            "completion_tokens": self.total_completion_tokens,
            "total_tokens": self.total_prompt_tokens
            + self.total_completion_tokens,
            "total_tool_calls": self.total_tool_calls,
            "tool_breakdown": self.tool_breakdown,
            "avg_tool_latency_ms": round(avg_latency * 1000, 2),
        }