---
title: "Order"
weight: 3
params:
  kind: "model"
---

| Property | Type | Required | Default | Description | Example |
|---|---|:---:|---|---|---|
| `complete` | boolean |  |  |  |  |
| `id` | int64 (formatted integer) |  |  |  |  |
| `petId` | int64 (formatted integer) |  |  |  |  |
| `quantity` | int32 (formatted integer) |  |  |  |  |
| `shipDate` | date-time (formatted string) |  |  |  |  |
| `status` | string |  |  | Order Status (one of: `"placed"`, `"approved"`, `"delivered"`) |  |
