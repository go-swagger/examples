---
title: "List pets"
linkTitle: "PetList"
weight: 4
params:
  kind: "operation"
  method: "GET"
  operationId: "PetList"
  path: "/api/v2/pet"
  tags: ["pet"]
---

```
GET /api/v2/pet
```

## Authentication

* roles (`admin`, `member`)

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `status` | query | []string (multi) | ✓ |  | Status values that need to be considered for filter |

## Responses

### 200 OK {#petlist-200}

Successful operation

Body: [][Pet](../../models/pet.md)

### 400 Bad Request {#petlist-400}

Invalid status value
