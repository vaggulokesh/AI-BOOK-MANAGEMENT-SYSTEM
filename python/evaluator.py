import json
from dataclasses import dataclass
from typing import Any, Dict
from models import LLMClient, Message


@dataclass
class EvaluationResult:
    is_accurate: bool
    is_complete: bool
    score: float
    feedback: str


class ResponseEvaluator:

    def __init__(self, llm_client: LLMClient, model_name: str):
        self.llm_client = llm_client
        self.model_name = model_name

    def evaluate(
        self, query: str, context: str, response: str
    ) -> EvaluationResult:
        prompt = (
            f"User Query: {query}\n"
            f"Context Data: {context}\n"
            f"Agent Response: {response}\n\n"
            "Evaluate response quality as raw JSON:\n"
            '{"is_accurate": true, "is_complete": true, "score": 0.95, "feedback": "..."}'
        )

        resp = self.llm_client.generate(
            model=self.model_name,
            messages=[
                Message(
                    role="system",
                    content="You are an AI QA evaluator. Output raw JSON.",
                ),
                Message(role="user", content=prompt),
            ],
            temperature=0.0,
        )

        content = resp.content.strip().strip("```json").strip("```").strip()
        data = json.loads(content)

        return EvaluationResult(
            is_accurate=data.get("is_accurate", True),
            is_complete=data.get("is_complete", True),
            score=float(data.get("score", 1.0)),
            feedback=data.get("feedback", ""),
        )