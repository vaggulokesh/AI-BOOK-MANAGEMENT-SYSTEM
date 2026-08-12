import time
from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional
from models import Message


@dataclass
class MemoryItem:
    timestamp: float
    message: Message
    metadata: Dict[str, Any] = field(default_factory=dict)


class ConversationMemory:

    def __init__(self, max_size: int = 20):
        self.max_size = max_size
        self._history: List[MemoryItem] = []
        self._context_store: Dict[str, Any] = {}

    def add_message(
        self, message: Message, metadata: Optional[Dict[str, Any]] = None
    ):
        item = MemoryItem(
            timestamp=time.time(),
            message=message,
            metadata=metadata or {},
        )
        self._history.append(item)
        if len(self._history) > self.max_size:
            self._history = self._history[-self.max_size :]

    def get_messages(self) -> List[Message]:
        return [item.message for item in self._history]

    def set_context(self, key: str, value: Any):
        self._context_store[key] = value

    def get_context(self, key: str, default: Any = None) -> Any:
        return self._context_store.get(key, default)

    def clear(self):
        self._history.clear()
        self._context_store.clear()