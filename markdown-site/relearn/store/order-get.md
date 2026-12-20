---
title: "Find purchase order by ID"
linkTitle: "OrderGet"
weight: 4
---

{{% badge style="blue" %}}GET{{% /badge %}} `/api/v2/store/order/{orderId}`

For valid response try integer IDs with value >= 1 and <= 10. Other values return an error

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `orderId` | path | int64 (formatted integer) | ✓ |  | ID of the order to fetch |

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: [Order](../schemas/order.md)

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid ID supplied

{{% /tab %}}
{{% tab title="404 Not Found" style="orange" %}}

Order not found

{{% /tab %}}
{{< /tabs >}}
