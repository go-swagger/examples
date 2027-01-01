---
title: "Polymorphism"
weight: 8
description: "A server and a client that exchange values of a three-level hierarchy of types"
---

A value in your API may be one of several types, with a field that tells which. The **polymorphism** example serves
a fleet of assets: trucks, vans, thermometers, cameras and depots. Each one is a subtype of `Asset`, and its field
`kind` names its type. The generated server and client read and write every asset with its own Go type.

{{% callout tip %}}
Source: [`polymorphism/`](https://github.com/go-swagger/examples/tree/master/polymorphism).
See also the go-swagger page on [base types and subtypes](https://goswagger.io/go-swagger/use-cases/codegen/models/polymorphism/).
The example needs go-swagger v0.39.0.
{{% /callout %}}

## The hierarchy

`Asset` declares the discriminator `kind`. A subtype is an `allOf` whose first member is a `$ref` to its parent.
`Vehicle` extends `Asset`, and `Truck` and `Van` extend `Vehicle`: `Vehicle` is an intermediate type. `Van` sets its
own discriminator value, `van`:

{{< code file="polymorphism/swagger.yml" lang="yaml" region="hierarchy" >}}

`Sensor` is an intermediate type too, with a discriminator of its own, `sensorType`, for its subtree. A thermometer
carries both fields: `{"kind":"Thermometer","sensorType":"Thermometer"}`.

{{< code file="polymorphism/swagger.yml" lang="yaml" region="switched" >}}

## The generated code

Each base type and each intermediate type becomes a Go interface. `Vehicle` embeds `Asset`, and adds the accessors of
its own properties:

{{< code file="polymorphism/models/vehicle.go" lang="go" lines="21-30" >}}

`Truck`, `Van`, `Thermometer`, `Camera` and `Depot` are structs that implement these interfaces. Build one with its
fields and setters:

```go
truck := &models.Truck{PayloadKg: 12000}
truck.SetID(new("t1"))
truck.SetWheels(6)
```

`json.Unmarshal` cannot fill an interface. The factories `UnmarshalAsset`, `UnmarshalVehicle` and `UnmarshalSensor`
read the discriminator first, then decode into the matching struct. A value below an intermediate type goes to the
factory of that type:

{{< code file="polymorphism/models/asset.go" lang="go" lines="162-181" >}}

The generated server and client call the factories for you. Your handlers get a `models.Asset`, and a type switch or
a type assertion tells you what it is. The store picks the sensors this way:

{{< code file="polymorphism/store/store.go" lang="go" region="sensors" >}}

## Every position

An asset can be a body parameter, a response, an element of an array (`Fleet`, or `[]Sensor` for `GET /sensors`), or
sit in an object. `Yard` holds assets as a property, in a map, a map of arrays and an array of arrays:

{{< code file="polymorphism/swagger.yml" lang="yaml" region="yard" >}}

The property `flagship` is behind the accessors `Flagship()` and `SetFlagship()`. The maps and arrays are fields.
`Yard` has its own `UnmarshalJSON`, which calls the factories for each value:

{{< code file="polymorphism/models/yard.go" lang="go" lines="24-43" >}}

The tests send each position through the generated client to the generated server, and check that each asset comes
back with the same Go type.

## Constraints

- Declare the discriminator as a string property, and list it in `required`.
- Give each type one parent: one `$ref` to a base type in its `allOf`.
- A discriminator value names one type, and the match is case-sensitive: `Van` is rejected, `van` is accepted.
- An unknown value fails the whole payload with `422`: a client built before the server adds a subtype rejects the
  new one.
- Do not expand the spec: `--with-expand` drops the link between a subtype and its base type.

The example's README lists the other constraints, and what does not work yet.

## Related

- [Task tracker](../task-tracker/) — a larger API, with composition and file uploads.
- [External types](../../customizing-codegen/external-types/) — external types in a base type and its subtypes.
