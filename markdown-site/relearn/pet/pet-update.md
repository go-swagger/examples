---
title: "Update an existing pet"
linkTitle: "PetUpdate"
weight: 5
---

{{% badge style="orange" %}}PUT{{% /badge %}} `/api/v2/pet`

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

Updated successfully

**Body**: [Pet](../schemas/pet.md)

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid ID supplied

{{% /tab %}}
{{% tab title="404 Not Found" style="orange" %}}

Pet not found

{{% /tab %}}
{{% tab title="422 Unprocessable Entity" style="orange" %}}

Validation exception

{{% /tab %}}
{{< /tabs >}}
