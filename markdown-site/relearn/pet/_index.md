---
title: "pet"
weight: 1
params:
  kind: "tag"
---

Everything about your pets

> [Find out more](https://swagger.io)

| Method | Operation | Path | Summary |
|---|---|---|---|
| {{% badge style="green" %}}POST{{% /badge %}} | [PetCreate](pet-create.md) | `/api/v2/pet` | Add a new pet to the store |
| {{% badge style="red" %}}DELETE{{% /badge %}} | [PetDelete](pet-delete.md) | `/api/v2/pet/{petId}` | Delete a pet |
| {{% badge style="blue" %}}GET{{% /badge %}} | [PetGet](pet-get.md) | `/api/v2/pet/{petId}` | Get a pet by its ID |
| {{% badge style="blue" %}}GET{{% /badge %}} | [PetList](pet-list.md) | `/api/v2/pet` | List pets |
| {{% badge style="orange" %}}PUT{{% /badge %}} | [PetUpdate](pet-update.md) | `/api/v2/pet` | Update an existing pet |
| {{% badge style="green" %}}POST{{% /badge %}} | [PetUploadImage](pet-upload-image.md) | `/api/v2/pet/{petId}/image` | Upload an image |
