---
title: "store"
weight: 2
params:
  kind: "tag"
---

Access to Petstore orders

| Method | Operation | Path | Summary |
|---|---|---|---|
| {{% badge style="blue" %}}GET{{% /badge %}} | [InventoryGet](inventory-get.md) | `/api/v2/store/inventory` | Return pet inventories by status |
| {{% badge style="green" %}}POST{{% /badge %}} | [OrderCreate](order-create.md) | `/api/v2/store/order` | Place an order for a pet |
| {{% badge style="red" %}}DELETE{{% /badge %}} | [OrderDelete](order-delete.md) | `/api/v2/store/order/{orderId}` | Delete purchase order by ID |
| {{% badge style="blue" %}}GET{{% /badge %}} | [OrderGet](order-get.md) | `/api/v2/store/order/{orderId}` | Find purchase order by ID |
