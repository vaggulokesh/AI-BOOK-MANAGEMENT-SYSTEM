import math
from dataclasses import dataclass, field
from typing import Any, Dict, List, Tuple


@dataclass
class Document:
    doc_id: str
    text: str
    vector: List[float]
    metadata: Dict[str, Any] = field(default_factory=dict)


@dataclass
class SearchResult:
    document: Document
    score: float


class VectorMemoryStore:

    def __init__(self):
        self.documents: Dict[str, Document] = {}

    def upsert(self, doc: Document):
        if not doc.vector:
            raise ValueError("Document vector cannot be empty")
        self.documents[doc.doc_id] = doc

    def search(self, query_vector: List[float], top_k: int = 3) -> List[SearchResult]:
        if not self.documents:
            return []

        results: List[SearchResult] = []
        for doc in self.documents.values():
            sim = self._cosine_similarity(query_vector, doc.vector)
            results.append(SearchResult(document=doc, score=sim))

        results.sort(key=lambda r: r.score, reverse=True)
        return results[:top_k]

    @staticmethod
    def _cosine_similarity(v1: List[float], v2: List[float]) -> float:
        if len(v1) != len(v2):
            return 0.0
        dot = sum(a * b for a, b in zip(v1, v2))
        norm_v1 = math.sqrt(sum(a * a for a in v1))
        norm_v2 = math.sqrt(sum(b * b for b in v2))
        if norm_v1 == 0.0 or norm_v2 == 0.0:
            return 0.0
        return dot / (norm_v1 * norm_v2)