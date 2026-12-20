---
title: "Delete a pet"
linkTitle: "PetDelete"
weight: 2
---

{{% badge style="red" %}}DELETE{{% /badge %}} `/api/v2/pet/{petId}`

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `api_key` | header | string |  |  |  |
| `petId` | path | int64 (formatted integer) | ✓ |  | Pet id to delete |

## Responses

{{< tabs >}}
{{% tab title="204 No Content" style="green" %}}

Deleted successfully

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid ID supplied

{{% /tab %}}
{{% tab title="404 Not Found" style="orange" %}}

Pet not found

{{% /tab %}}
{{< /tabs >}}
