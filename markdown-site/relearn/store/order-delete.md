---
title: "Delete purchase order by ID"
linkTitle: "OrderDelete"
weight: 3
---

{{% badge style="red" %}}DELETE{{% /badge %}} `/api/v2/store/order/{orderId}`

For valid response try integer IDs with positive integer value. Negative or non-integer values will generate API errors

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Parameters

| Parameter | In | Type | Required | Default | Description |
|---|---|---|:---:|---|---|
| `orderId` | path | int64 (formatted integer) | ✓ |  | ID of the order that needs to be deleted |

## Responses

{{< tabs >}}
{{% tab title="204 No Content" style="green" %}}

Deleted successfully

{{% /tab %}}
{{% tab title="400 Bad Request" style="orange" %}}

Invalid ID supplied

{{% /tab %}}
{{% tab title="404 Not Found" style="orange" %}}

Order not found

{{% /tab %}}
{{< /tabs >}}
