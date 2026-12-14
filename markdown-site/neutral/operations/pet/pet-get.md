---
title: "Get a pet by its ID"
linkTitle: "PetGet"
weight: 3
params:
  kind: "operation"
  method: "GET"
  operationId: "PetGet"
  path: "/api/v2/pet/{petId}"
  tags: ["pet"]
---

```
GET /api/v2/pet/{petId}
```

## Authentication

* roles (`admin`, `member`)

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `petId` | path | int64 (formatted integer) | ✓ |  | ID of pet to return |

## Responses

### 200 OK {#petget-200}

Successful operation

Body: [Pet](../../models/pet.md)

### 400 Bad Request {#petget-400}

Invalid ID supplied

### 404 Not Found {#petget-404}

Pet not found
