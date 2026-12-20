---
title: "Operations"
weight: 10
params:
  kind: "operations"
---

| Operation | Method | Path | Summary |
|---|---|---|---|
| [InventoryGet](store/inventory-get.md) | GET | `/api/v2/store/inventory` | Return pet inventories by status |
| [OrderCreate](store/order-create.md) | POST | `/api/v2/store/order` | Place an order for a pet |
| [OrderDelete](store/order-delete.md) | DELETE | `/api/v2/store/order/{orderId}` | Delete purchase order by ID |
| [OrderGet](store/order-get.md) | GET | `/api/v2/store/order/{orderId}` | Find purchase order by ID |
| [PetCreate](pet/pet-create.md) | POST | `/api/v2/pet` | Add a new pet to the store |
| [PetDelete](pet/pet-delete.md) | DELETE | `/api/v2/pet/{petId}` | Delete a pet |
| [PetGet](pet/pet-get.md) | GET | `/api/v2/pet/{petId}` | Get a pet by its ID |
| [PetList](pet/pet-list.md) | GET | `/api/v2/pet` | List pets |
| [PetUpdate](pet/pet-update.md) | PUT | `/api/v2/pet` | Update an existing pet |
| [PetUploadImage](pet/pet-upload-image.md) | POST | `/api/v2/pet/{petId}/image` | Upload an image |
