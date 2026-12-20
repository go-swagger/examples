---
title: "Delete purchase order by ID"
linkTitle: "OrderDelete"
weight: 3
params:
  kind: "operation"
  method: "DELETE"
  operationId: "OrderDelete"
  path: "/api/v2/store/order/{orderId}"
  tags: ["store"]
---

```
DELETE /api/v2/store/order/{orderId}
```

For valid response try integer IDs with positive integer value. Negative or non-integer values will generate API errors

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `orderId` | path | int64 (formatted integer) | ✓ |  | ID of the order that needs to be deleted |

## Responses

### 204 No Content {#orderdelete-204}

Deleted successfully

### 400 Bad Request {#orderdelete-400}

Invalid ID supplied

### 404 Not Found {#orderdelete-404}

Order not found
