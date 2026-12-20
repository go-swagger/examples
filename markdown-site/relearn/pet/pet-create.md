---
title: "Add a new pet to the store"
linkTitle: "PetCreate"
weight: 1
---

{{% badge style="green" %}}POST{{% /badge %}} `/api/v2/pet`

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `body` | body | [Pet](../schemas/pet.md) | ✓ |  | Pet object that needs to be added to the store |

## Responses

{{< tabs >}}
{{% tab title="201 Created" style="green" %}}

Created

**Body**: [Pet](../schemas/pet.md)

| Header | Type | Description |
|---|---|---|
| `Location` | uri (formatted string) | URL of the new pet |

```json
{
  "id": 12,
  "name": "doggie",
  "photoUrls": [],
  "status": "available"
}
```

{{% /tab %}}
{{% tab title="422 Unprocessable Entity" style="orange" %}}

Invalid input

{{% /tab %}}
{{< /tabs >}}
