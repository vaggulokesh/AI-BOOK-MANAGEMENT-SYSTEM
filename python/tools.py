import json
from typing import Any, Dict
from domain_catalog import CatalogService
from domain_orders import OrderService
from tools_base import BaseTool


class InventoryTool(BaseTool):

    def __init__(self, catalog: CatalogService):
        self.catalog = catalog

    @property
    def name(self) -> str:
        return "check_inventory"

    @property
    def description(self) -> str:
        return "Search books or check inventory stock levels."

    @property
    def parameters_schema(self) -> Dict[str, Any]:
        return {
            "type": "object",
            "properties": {
                "query": {
                    "type": "string",
                    "description": "Book title, author or genre query",
                }
            },
            "required": ["query"],
        }

    def execute(self, **kwargs: Any) -> str:
        query = kwargs.get("query", "")
        results = self.catalog.search(query)
        return json.dumps([b.__dict__ for b in results])


class PricingTool(BaseTool):

    def __init__(self, catalog: CatalogService):
        self.catalog = catalog

    @property
    def name(self) -> str:
        return "calculate_discount"

    @property
    def description(self) -> str:
        return "Calculate bulk purchase discount quote for a book."

    @property
    def parameters_schema(self) -> Dict[str, Any]:
        return {
            "type": "object",
            "properties": {
                "isbn": {"type": "string", "description": "Book ISBN"},
                "quantity": {
                    "type": "integer",
                    "description": "Number of copies",
                },
            },
            "required": ["isbn", "quantity"],
        }

    def execute(self, **kwargs: Any) -> str:
        isbn = kwargs.get("isbn", "")
        quantity = int(kwargs.get("quantity", 1))
        book = self.catalog.get_by_isbn(isbn)
        if not book:
            return f"Error: ISBN {isbn} not found"

        discount = 0.15 if quantity >= 10 else (0.05 if quantity >= 5 else 0.0)
        final_price = book.price * (1.0 - discount)
        return json.dumps(
            {
                "isbn": isbn,
                "original_price": book.price,
                "quantity": quantity,
                "discount": f"{int(discount*100)}%",
                "total_quote": final_price * quantity,
            }
        )