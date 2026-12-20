---
title: "Add a new pet to the store"
linkTitle: "PetCreate"
weight: 1
params:
  kind: "operation"
  method: "POST"
  operationId: "PetCreate"
  path: "/api/v2/pet"
  tags: ["pet"]
---

```
POST /api/v2/pet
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

### 201 Created {#petcreate-201}

Created

Body: [Pet](../../models/pet.md)

| Header | Type | Default | Description |
|---|---|---|---|
| `Location` | uri (formatted string) |  | URL of the new pet |

Example, `application/json`:

```json
{
  "id": 12,
  "name": "doggie",
  "photoUrls": [],
  "status": "available"
}
```

### 422 Unprocessable Entity {#petcreate-422}

Invalid input
