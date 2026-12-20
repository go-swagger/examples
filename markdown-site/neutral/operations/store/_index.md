---
title: "store"
weight: 2
params:
  kind: "tag"
---

Access to Petstore orders

| Operation | Method | Path | Summary |
|---|---|---|---|
| [InventoryGet](inventory-get.md) | GET | `/api/v2/store/inventory` | Return pet inventories by status |
| [OrderCreate](order-create.md) | POST | `/api/v2/store/order` | Place an order for a pet |
| [OrderDelete](order-delete.md) | DELETE | `/api/v2/store/order/{orderId}` | Delete purchase order by ID |
| [OrderGet](order-get.md) | GET | `/api/v2/store/order/{orderId}` | Find purchase order by ID |
