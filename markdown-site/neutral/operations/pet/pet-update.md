---
title: "Update an existing pet"
linkTitle: "PetUpdate"
weight: 5
params:
  kind: "operation"
  method: "PUT"
  operationId: "PetUpdate"
  path: "/api/v2/pet"
  tags: ["pet"]
---

```
PUT /api/v2/pet
```

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `body` | body | [Pet](../../models/pet.md) | ✓ |  | Pet object that needs to be added to the store |

## Responses

### 201 Created {#petupdate-201}

Updated successfully

Body: [Pet](../../models/pet.md)

### 400 Bad Request {#petupdate-400}

Invalid ID supplied

### 404 Not Found {#petupdate-404}

Pet not found

### 422 Unprocessable Entity {#petupdate-422}

Validation exception
