from abc import ABC, abstractmethod
from typing import List


class BaseGuardrail(ABC):

    @abstractmethod
    def validate_input(self, text: str) -> None:
        pass

    @abstractmethod
    def validate_output(self, text: str) -> None:
        pass


class ContentFilterGuardrail(BaseGuardrail):

    def __init__(self, blocked_keywords: List[str]):
        self.blocked_keywords = [kw.lower() for kw in blocked_keywords]

    def validate_input(self, text: str) -> None:
        lower_text = text.lower()
        for kw in self.blocked_keywords:
            if kw in lower_text:
                raise ValueError(f"Input blocked by guardrail: contains '{kw}'")

    def validate_output(self, text: str) -> None:
        if not text or not text.strip():
            raise ValueError("Output blocked: generated response is empty")


class CompositeGuardrail(BaseGuardrail):

    def __init__(self, guardrails: List[BaseGuardrail]):
        self.guardrails = guardrails

    def validate_input(self, text: str) -> None:
        for g in self.guardrails:
            g.validate_input(text)

    def validate_output(self, text: str) -> None:
        for g in self.guardrails:
            g.validate_output(text)