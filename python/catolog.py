from dataclasses import dataclass, field
from typing import Dict, List, Optional


@dataclass
class Book:
    isbn: str
    title: str
    author: str
    genre: str
    price: float
    stock: int
    tags: List[str] = field(default_factory=list)


class CatalogService:

    def __init__(self):
        self._books: Dict[str, Book] = {}
        self._seed_data()

    def _seed_data(self):
        self._books["978-0134190440"] = Book(
            isbn="978-0134190440",
            title="The Go Programming Language",
            author="Donovan & Kernighan",
            genre="Technical",
            price=42.50,
            stock=20,
            tags=["golang", "systems"],
        )
        self._books["978-0596007126"] = Book(
            isbn="978-0596007126",
            title="Head First Design Patterns",
            author="Freeman & Robson",
            genre="Architecture",
            price=48.00,
            stock=15,
            tags=["design", "oop"],
        )

    def get_by_isbn(self, isbn: str) -> Optional[Book]:
        return self._books.get(isbn)

    def search(self, query: str) -> List[Book]:
        q = query.lower()
        return [
            b
            for b in self._books.values()
            if q in b.title.lower()
            or q in b.author.lower()
            or q in b.genre.lower()
        ]

    def update_stock(self, isbn: str, delta: int) -> bool:
        book = self._books.get(isbn)
        if not book or (book.stock + delta < 0):
            return False
        book.stock += delta
        return True