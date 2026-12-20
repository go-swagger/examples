---
title: "Get a pet by its ID"
linkTitle: "PetGet"
weight: 3
---

{{% badge style="blue" %}}GET{{% /badge %}} `/api/v2/pet/{petId}`

{{% callout style="info" title="Authentication" icon="lock" %}}

* roles (`admin`, `member`)
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `petId` | path | int64 (formatted integer) | ✓ |  | ID of pet to return |

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: [Pet](../schemas/pet.md)

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid ID supplied

{{% /tab %}}
{{% tab title="404 Not Found" style="orange" %}}

Pet not found

{{% /tab %}}
{{< /tabs >}}
