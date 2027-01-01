# Polymorphism

A server and a client that exchange assets of many kinds: trucks, vans, thermometers, cameras and depots. Each asset is
a subtype of one base type, `Asset`, and its field `kind` tells which type it is.

This example needs go-swagger v0.39.0. Earlier versions do not build its models.

The rules are described in the documentation: [Base types and subtypes][doc-polymorphism].

## The hierarchy

```
Asset [kind]                      base type: kind, id, name
├── Vehicle                       intermediate type: wheels
│   ├── Truck                     payloadKg
│   └── Van                       seats; its kind is "van"
├── Sensor [sensorType]           intermediate type with a discriminator of its own: unit
│   ├── Thermometer               minC, maxC
│   └── Camera                    resolution
└── Depot                         city, and any other key with a string value
```

In [`swagger.yml`](swagger.yml):

- `Asset` declares `discriminator: kind`, and lists `kind` in `required`.
- Each subtype is an `allOf` whose first member is a `$ref` to its parent, and whose second member adds properties.
- `Vehicle` and `Sensor` are intermediate types: they extend `Asset`, and other types extend them.
- `Sensor` declares a second discriminator, `sensorType`, for its subtree. A thermometer carries both fields:
  `{"kind":"Thermometer","sensorType":"Thermometer"}`.
- `Van` sets `x-discriminator-value: van`: its `kind` is `van`, not `Van`.
- `Depot` keeps the keys it does not declare, with `additionalProperties: {type: string}`.
- The property `name` of `Asset` has `x-go-name: Label`: its Go accessor is `Label()`, its JSON name stays `name`.

## The Go types

| Definition | Go |
|---|---|
| `Asset` | the interface `Asset`, with a getter and a setter per property: `Kind()`, `ID()`, `SetID(*string)`, `Label()`... |
| `Vehicle` | the interface `Vehicle`, which embeds `Asset` and adds `Wheels()` and `SetWheels(int32)` |
| `Sensor` | the interface `Sensor`, which embeds `Asset` and adds `SensorType()`, `Unit()` and their setters |
| `Truck`, `Van`, `Thermometer`, `Camera`, `Depot` | structs. Their own properties are exported fields, such as `Truck.PayloadKg`. The inherited ones are unexported, behind the accessors |
| `Fleet` | `type Fleet []Asset`, with its own `UnmarshalJSON` |
| `Yard` | a struct with its own `UnmarshalJSON` |

Build a truck like this:

```go
truck := &models.Truck{PayloadKg: 12000}
truck.SetID(new("t1"))
truck.SetWheels(6)
```

`json.Unmarshal` cannot fill an interface. Read a value with the factories: `UnmarshalAsset`, `UnmarshalVehicle`,
`UnmarshalSensor`, and their `...Slice` variants. Each factory reads the discriminator, then decodes into the struct
of the matching type:

| JSON | `UnmarshalAsset` | `UnmarshalVehicle` | `UnmarshalSensor` |
|---|---|---|---|
| `{"kind":"Truck","id":"t1"}` | `*models.Truck` | `*models.Truck` | error: `sensorType` is required |
| `{"kind":"Camera","sensorType":"Camera","id":"c1"}` | `*models.Camera` | error: invalid kind | `*models.Camera` |
| `{"kind":"Vehicle","id":"x1"}` | `*models.vehicle` | `*models.vehicle` | error: `sensorType` is required |
| `{"kind":"Asset","id":"a1"}` | `*models.asset` | error: invalid kind | error: `sensorType` is required |

A value may name the base type or an intermediate type. It then decodes into an unexported struct, such as
`models.vehicle`, which implements the interface.

The generated server and client call the factories for you.

## Every position

An asset can travel in every position of a payload:

| Where | Spec | Go |
|---|---|---|
| a body parameter | `POST /assets` | `models.Asset` |
| a response | `GET /assets/{id}` | `models.Asset` |
| an array response | `GET /sensors` | `[]models.Sensor`, an array of an intermediate type |
| a named array | `GET /assets` returns a `Fleet` | `models.Fleet` |
| a property | `Yard.flagship` | unexported, `Flagship()` and `SetFlagship(Asset)` |
| a map | `Yard.assets` | `Assets map[string]Asset` |
| a map of arrays | `Yard.zones` | `Zones map[string][]Asset` |
| an array of arrays | `Yard.rows` | `Rows [][]Asset` |
| a subtype | `Yard.escort` | `Escort *Truck`: a subtype is a plain struct |

[`polymorphism_test.go`](polymorphism_test.go) sends each one through the generated client to the generated server,
and checks that it comes back with the same Go type and the same values.

## Generate it

```shell
swagger generate server -A Fleet -f swagger.yml
swagger generate client -A Fleet -f swagger.yml
```

`go generate ./restapi` runs the first command. `swagger generate` logs what it found:

```
INFO "Vehicle" extends "Asset" and is extended in turn: it is an intermediate type, with the discriminator "kind" it inherits
INFO "Sensor" declares the discriminator "sensorType" for its subtree, below "kind" of "Asset": its descendants carry kind, sensorType
```

## Run it

```shell
go run ./cmd/fleet-server --port 8080
```

```shell
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' \
  -d '{"kind":"Truck","id":"t1","name":"Big Blue","wheels":6,"payloadKg":12000}'
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' \
  -d '{"kind":"Thermometer","sensorType":"Thermometer","id":"th1","unit":"C","minC":-20,"maxC":50}'
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' \
  -d '{"kind":"Depot","id":"d1","city":"Lyon","manager":"Ada"}'
curl -i localhost:8080/api/assets
curl -i localhost:8080/api/sensors
curl -i -X PUT localhost:8080/api/yards/north -H 'Content-Type: application/json' \
  -d '{"name":"north","flagship":{"kind":"van","id":"v1"},"zones":{"cold":[{"kind":"Thermometer","sensorType":"Thermometer","id":"th2"}]}}'
```

`GET /api/sensors` returns the thermometer only. The depot comes back with `"manager":"Ada"`.

These requests fail with `422 Unprocessable Entity`:

```shell
# no type has the kind Boat
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' -d '{"kind":"Boat","id":"b1"}'
# the kind of a van is "van": the match is case-sensitive
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' -d '{"kind":"Van","id":"v1"}'
# a sensor needs sensorType too
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' -d '{"kind":"Camera","id":"c1"}'
# a truck has 2 wheels at least
curl -i localhost:8080/api/assets -H 'Content-Type: application/json' -d '{"kind":"Truck","id":"t1","wheels":1}'
```

## Constraints

Keep to these rules, and the generated code builds and decodes every value.

- **Declare the discriminator as a required string property.** `swagger generate` rejects a discriminator missing from
  `required`. An `integer` discriminator passes the spec check, but the generated code does not compile.
- **One parent per type.** A subtype is an `allOf` with one `$ref` to its parent, plus inline members or `$ref`s to
  types that are not polymorphic. An `allOf` with `$ref`s to two base types gives a struct that holds one value of
  each, with a `codegen.polymorphism` warning: the type is not a subtype of either. `swagger validate` rejects a
  diamond, where a type reaches the same ancestor twice.
- **A discriminator value names one type.** It is the `x-discriminator-value` of the type, else its `x-class`, else
  the definition name. The match is case-sensitive.
- **An intermediate type may declare its own discriminator.** Declare it as a required property too. Each value below
  it then carries both fields, and both hold the same type name.
- **An unknown value fails the whole payload.** A client built before the server added a subtype rejects the new one.
  go-swagger/go-swagger#3645 tracks this.
- **Do not expand the spec.** `--with-expand` and `swagger expand` replace each `$ref` with a copy, so subtypes lose
  their base type. Keep the default minimal flattening, or use `--with-flatten=full`.
- **The factories do not validate.** `UnmarshalAsset` of `{"kind":"Truck"}` returns a truck without an `id`. The
  server validates each body; call `Validate` on values you read yourself.

What does not work yet:

- `swagger generate cli` with a discriminator does not build (go-swagger/go-swagger#3658).
- A tuple of a base type (`items` as an array) needs `--skip-validation`.

Three quirks show in this example:

- A yard sent without `rows` comes back with `"rows":null`, as the yard `north` above.

- The extra keys of a depot land in `Depot.DepotAO1P1.DepotAO1P1`, a map named after the `allOf` member that declares
  them: `depot.DepotAO1P1.DepotAO1P1["manager"]`.
- When the two discriminators of a sensor disagree, as in `{"kind":"Camera","sensorType":"Thermometer"}`, the error
  names `kind`: `invalid kind value: "Camera"`.

## Files

| File | Content |
|---|---|
| [`swagger.yml`](swagger.yml) | the spec |
| [`restapi/configure_fleet.go`](restapi/configure_fleet.go) | the handlers, hand-written |
| [`store/`](store) | the assets and the yards, in memory, hand-written |
| [`polymorphism_test.go`](polymorphism_test.go) | the generated client calls the generated server |

[doc-polymorphism]: https://goswagger.io/go-swagger/use-cases/codegen/models/polymorphism/
