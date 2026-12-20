---
title: "Return pet inventories by status"
linkTitle: "InventoryGet"
weight: 1
---

{{% badge style="blue" %}}GET{{% /badge %}} `/api/v2/store/inventory`

{{% callout style="info" title="Authentication" icon="lock" %}}

One of:

* roles (`admin`)
* keys
{{% /callout %}}

## Responses

{{< tabs >}}
{{% tab title="200 OK" style="green" %}}

Successful operation

**Body**: map of int32 (formatted integer)

{{% /tab %}}
{{< /tabs >}}
