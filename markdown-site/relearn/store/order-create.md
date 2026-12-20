---
title: "Place an order for a pet"
linkTitle: "OrderCreate"
weight: 2
---

{{% badge style="green" %}}POST{{% /badge %}} `/api/v2/store/order`

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `body` | body | [Order](../schemas/order.md) | ✓ |  | order placed for purchasing the pet |

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: [Order](../schemas/order.md)

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid order

{{% /tab %}}
{{< /tabs >}}
