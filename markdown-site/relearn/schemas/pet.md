---
title: "Pet"
weight: 4
params:
  kind: "model"
---

| Property | Type | Required | Default | Description | Example |
|---|---|:---:|---|---|---|
| `category` | [Category](category.md) |  |  |  |  |
| `id` | int64 (formatted integer) |  |  |  |  |
| `name` | string | ✓ |  |  | `doggie` |
| `photoUrls` | []string | ✓ |  |  |  |
| `status` | string |  |  | pet status in the store (one of: `"available"`, `"pending"`, `"sold"`) |  |
| `tags` | [][Tag](tag.md) |  |  |  |  |
