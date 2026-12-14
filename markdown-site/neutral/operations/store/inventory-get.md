---
title: "Return pet inventories by status"
linkTitle: "InventoryGet"
weight: 1
params:
  kind: "operation"
  method: "GET"
  operationId: "InventoryGet"
  path: "/api/v2/store/inventory"
  tags: ["store"]
---

```
GET /api/v2/store/inventory
```

## Authentication

One of:

* roles (`admin`)
* keys

## Responses

### 200 OK {#inventoryget-200}

Successful operation

Body: map of int32 (formatted integer)
