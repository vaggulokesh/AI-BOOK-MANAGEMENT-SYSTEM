import os
from dataclasses import dataclass, field
from typing import Optional


@dataclass
class Config:
    environment: str = os.getenv("APP_ENV", "development")
    llm_provider: str = os.getenv("LLM_PROVIDER", "openai")
    api_key: str = field(default_factory=lambda: os.getenv("OPENAI_API_KEY", ""))
    base_url: str = os.getenv("LLM_BASE_URL", "https://api.openai.com/v1")
    model_name: str = os.getenv("LLM_MODEL", "gpt-4o")
    temperature: float = float(os.getenv("TEMPERATURE", "0.2"))
    max_tokens: int = int(os.getenv("MAX_TOKENS", "2048"))
    timeout_seconds: float = float(os.getenv("TIMEOUT_SECONDS", "30.0"))
    max_iterations: int = int(os.getenv("MAX_ITERATIONS", "10"))
    log_level: str = os.getenv("LOG_LEVEL", "INFO")

    def validate(self) -> None:
        if not self.api_key and self.llm_provider != "mock":
            raise ValueError(f"API key is required for provider: {self.llm_provider}")
        if self.max_iterations <= 0:
            raise ValueError("max_iterations must be greater than zero")
        if self.timeout_seconds <= 0:
            raise ValueError("timeout_seconds must be a positive number")


def load_config() -> Config:
    cfg = Config()
    cfg.validate()
    return cfg