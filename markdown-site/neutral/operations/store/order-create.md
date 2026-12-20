---
title: "Place an order for a pet"
linkTitle: "OrderCreate"
weight: 2
params:
  kind: "operation"
  method: "POST"
  operationId: "OrderCreate"
  path: "/api/v2/store/order"
  tags: ["store"]
---

```
POST /api/v2/store/order
```

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `body` | body | [Order](../../models/order.md) | ✓ |  | order placed for purchasing the pet |

## Responses

### 200 OK {#ordercreate-200}

Successful operation

Body: [Order](../../models/order.md)

### 400 Bad Request {#ordercreate-400}

Invalid order
