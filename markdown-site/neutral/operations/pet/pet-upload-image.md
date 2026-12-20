---
title: "Upload an image"
linkTitle: "PetUploadImage"
weight: 6
params:
  kind: "operation"
  method: "POST"
  operationId: "PetUploadImage"
  path: "/api/v2/pet/{petId}/image"
  tags: ["pet"]
---

```
POST /api/v2/pet/{petId}/image
```

## Authentication

One of:

* roles (`admin`)
* keys

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `additionalMetadata` | formData | string |  |  | Additional data to pass to server |
| `file` | formData | file |  |  | file to upload |
| `petId` | path | int64 (formatted integer) | ✓ |  | ID of pet to update |

## Responses

### 200 OK {#petuploadimage-200}

Successful operation

Body: [ApiResponse](../../models/api-response.md)
