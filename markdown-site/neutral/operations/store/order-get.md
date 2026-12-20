---
title: "Find purchase order by ID"
linkTitle: "OrderGet"
weight: 4
params:
  kind: "operation"
  method: "GET"
  operationId: "OrderGet"
  path: "/api/v2/store/order/{orderId}"
  tags: ["store"]
---

```
GET /api/v2/store/order/{orderId}
```

For valid response try integer IDs with value >= 1 and <= 10. Other values return an error

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `orderId` | path | int64 (formatted integer) | ✓ |  | ID of the order to fetch |

## Responses

### 200 OK {#orderget-200}

Successful operation

Body: [Order](../../models/order.md)

### 400 Bad Request {#orderget-400}

Invalid ID supplied

### 404 Not Found {#orderget-404}

Order not found
