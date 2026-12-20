---
title: "Delete a pet"
linkTitle: "PetDelete"
weight: 2
params:
  kind: "operation"
  method: "DELETE"
  operationId: "PetDelete"
  path: "/api/v2/pet/{petId}"
  tags: ["pet"]
---

```
DELETE /api/v2/pet/{petId}
```

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `api_key` | header | string |  |  |  |
| `petId` | path | int64 (formatted integer) | ✓ |  | Pet id to delete |

## Responses

### 204 No Content {#petdelete-204}

Deleted successfully

### 400 Bad Request {#petdelete-400}

Invalid ID supplied

### 404 Not Found {#petdelete-404}

Pet not found
