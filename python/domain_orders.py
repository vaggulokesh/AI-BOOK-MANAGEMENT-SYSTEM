import time
from dataclasses import dataclass, field
from typing import Dict, List, Optional
from domain_catalog import CatalogService


@dataclass
class OrderItem:
    isbn: str
    quantity: int
    unit_price: float


@dataclass
class Order:
    order_id: str
    customer_id: str
    items: List[OrderItem]
    total_amount: float
    status: str
    created_at: float = field(default_factory=time.time)


class OrderService:

    def __init__(self, catalog: CatalogService):
        self.catalog = catalog
        self._orders: Dict[str, Order] = {}

    def create_order(
        self, customer_id: str, items_req: List[Dict[str, Any]]
    ) -> Order:
        order_items: List[OrderItem] = []
        total = 0.0

        for req in items_req:
            isbn = req["isbn"]
            qty = req["quantity"]
            book = self.catalog.get_by_isbn(isbn)
            if not book or book.stock < qty:
                raise ValueError(f"Stock unavailable for ISBN {isbn}")
            order_items.append(
                OrderItem(isbn=isbn, quantity=qty, unit_price=book.price)
            )
            total += book.price * qty

        for item in order_items:
            self.catalog.update_stock(item.isbn, -item.quantity)

        order_id = f"ORD-{int(time.time() * 1000)}"
        order = Order(
            order_id=order_id,
            customer_id=customer_id,
            items=order_items,
            total_amount=total,
            status="CONFIRMED",
        )
        self._orders[order_id] = order
        return order

    def get_order(self, order_id: str) -> Optional[Order]:
        return self._orders.get(order_id)