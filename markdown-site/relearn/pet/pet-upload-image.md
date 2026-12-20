---
title: "Upload an image"
linkTitle: "PetUploadImage"
weight: 6
---

{{% badge style="green" %}}POST{{% /badge %}} `/api/v2/pet/{petId}/image`

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `additionalMetadata` | formData | string |  |  | Additional data to pass to server |
| `file` | formData | file |  |  | file to upload |
| `petId` | path | int64 (formatted integer) | ✓ |  | ID of pet to update |

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: [ApiResponse](../schemas/api-response.md)

{{% /tab %}}
{{< /tabs >}}
