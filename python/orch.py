import json
import time
from typing import Any, Dict
from config import Config
from guardrails import BaseGuardrail
from memory import ConversationMemory
from models import LLMClient, Message
from telemetry import MetricsCollector, StructuredLogger
from tools_base import ToolRegistry


class AgentOrchestrator:

    def __init__(
        self,
        config: Config,
        llm_client: LLMClient,
        tool_registry: ToolRegistry,
        memory: ConversationMemory,
        guardrail: BaseGuardrail,
        logger: StructuredLogger,
        metrics: MetricsCollector,
    ):
        self.cfg = config
        self.llm = llm_client
        self.tools = tool_registry
        self.memory = memory
        self.guardrail = guardrail
        self.logger = logger
        self.metrics = metrics

    def run(self, user_query: str, trace_id: str = "trace-001") -> str:
        self.guardrail.validate_input(user_query)
        self.memory.add_message(Message(role="user", content=user_query))
        self.logger.info("Starting processing loop", trace_id, {"query": user_query})

        for iteration in range(self.cfg.max_iterations):
            messages = self.memory.get_messages()
            tool_defs = self.tools.get_definitions()

            resp = self.llm.generate(
                model=self.cfg.model_name,
                messages=messages,
                tools=tool_defs,
                temperature=self.cfg.temperature,
            )
            self.metrics.record_tokens(resp.prompt_tokens, resp.completion_tokens)

            assistant_msg = Message(
                role="assistant",
                content=resp.content,
                tool_calls=resp.tool_calls if resp.tool_calls else None,
            )
            self.memory.add_message(assistant_msg)

            if not resp.tool_calls:
                self.guardrail.validate_output(resp.content)
                self.logger.info("Agent execution completed", trace_id, {"iterations": iteration + 1})
                return resp.content

            for tc in resp.tool_calls:
                tool_name = tc.function.name
                raw_args = tc.function.arguments
                self.logger.info("Executing tool", trace_id, {"tool": tool_name, "args": raw_args})

                tool = self.tools.get(tool_name)
                start_t = time.time()
                if not tool:
                    result = f"Error: Tool {tool_name} not found"
                else:
                    try:
                        args = json.loads(raw_args) if raw_args else {}
                        result = tool.execute(**args)
                    except Exception as e:
                        result = f"Error executing tool: {str(e)}"

                self.metrics.record_tool_call(tool_name, time.time() - start_t)
                self.memory.add_message(
                    Message(role="tool", content=result, tool_call_id=tc.id)
                )

        raise RuntimeError(f"Agent loop exceeded max iterations ({self.cfg.max_iterations})")