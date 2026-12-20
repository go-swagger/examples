---
title: "List pets"
linkTitle: "PetList"
weight: 4
---

{{% badge style="blue" %}}GET{{% /badge %}} `/api/v2/pet`

{{% callout style="info" title="Authentication" icon="lock" %}}

* roles (`admin`, `member`)
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `status` | query | []string (multi) | ✓ |  | Status values that need to be considered for filter |

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: [][Pet](../schemas/pet.md)

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid status value

{{% /tab %}}
{{< /tabs >}}
