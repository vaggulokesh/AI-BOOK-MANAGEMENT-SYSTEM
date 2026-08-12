import json
from dataclasses import dataclass
from typing import Any, Dict, List
from models import LLMClient, Message


@dataclass
class PlanStep:
    step_id: int
    description: str
    tool_name: str
    parameters: Dict[str, Any]


@dataclass
class ExecutionPlan:
    goal: str
    steps: List[PlanStep]


class AgentPlanner:

    def __init__(self, llm_client: LLMClient, model_name: str):
        self.llm_client = llm_client
        self.model_name = model_name

    def create_plan(
        self, goal: str, available_tools: List[Dict[str, Any]]
    ) -> ExecutionPlan:
        prompt = (
            f'Goal: "{goal}"\n'
            f"Available Tools: {json.dumps(available_tools)}\n\n"
            "Create a step-by-step operational plan in JSON format:\n"
            '{\n  "goal": "...",\n  "steps": [\n'
            '    {"step_id": 1, "description": "...", "tool_name": "...", "parameters": {}}\n'
            "  ]\n}"
        )

        resp = self.llm_client.generate(
            model=self.model_name,
            messages=[
                Message(
                    role="system",
                    content="You are an agent task planner. Output raw JSON only.",
                ),
                Message(role="user", content=prompt),
            ],
            temperature=0.1,
        )

        content = resp.content.strip().strip("```json").strip("```").strip()
        data = json.loads(content)

        steps = [
            PlanStep(
                step_id=s["step_id"],
                description=s["description"],
                tool_name=s.get("tool_name", ""),
                parameters=s.get("parameters", {}),
            )
            for s in data.get("steps", [])
        ]
        return ExecutionPlan(goal=data.get("goal", goal), steps=steps)