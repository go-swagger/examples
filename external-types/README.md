# External types

The models of a network of weather stations, built from Go types of our own. `x-go-type` tells the generator to use
an existing Go type instead of generating one:

```yaml
altitude:
  x-go-type:
    type: Altitude
    import:
      package: github.com/go-swagger/examples/external-types/geo
```

`altitude` becomes a field of type `geo.Altitude`, and the generated `Validate` calls `Altitude.Validate`.

This example needs go-swagger v0.39.0. It generates a server and a client, and builds them. Nothing runs them yet.

The rules are described in the documentation: [Use your own Go types][doc-external-types].

## The Go types

The generator does not read these packages. Each type that the models validate has the methods `Validate` and
`ContextValidate`; the others are marked with `noValidation`.

| Package | Types | Imported as |
|---|---|---|
| [`models`](models/station_types.go) (hand-written file) | `StationCode`, `SensorSpec`, `Floor`, `Snapshot` | no import: the spec gives no `import` |
| [`geo`](geo) | `Altitude`, `Zone`, `Point`, `Path` (a slice), `Labels` (a map), `Shape` and `Region` (interfaces) | `geo`, or the alias set in the spec |
| [`go-units`](go-units) | `Celsius`, `Level` | `go_units`: the generator names the import after the directory |
| [`errors`](errors) | `Code` | `errorsext`: `errors` is taken by `github.com/go-openapi/errors` |
| [`radar`](radar) | `Image`, an `io.Reader` | `radar` |
| `time`, `net/http`, `net/url`, `encoding/json` | `Time`, `Duration`, `Request`, `URL`, `RawMessage` | `timeext`, `httpext`, `url`, `jsonext` |
| `github.com/go-openapi/strfmt` | `DateTime`, `Email` | `strfmt`: every model imports it already |

## What the spec shows

[`swagger.yml`](swagger.yml) has one section per topic.

**1. Where the type comes from, and when it is a pointer** (`Station`)

| Property | Go field |
|---|---|
| `code`, a `$ref` to `StationCode` | `StationCode` |
| `altitude` | `geo.Altitude` |
| `zones`, with `alias: climate` | `[]climate.Zone` |
| `requiredAltitude`, required | `*geo.Altitude`: a required property is a pointer |
| `requiredZones`, required | `[]climate.Zone`: a slice never is |
| `nullableAltitude`, with `hints.nullable: true` | `*geo.Altitude` |
| `nullableFloor`, with `x-nullable: true` | `*Floor` |
| `nullableCode`, `x-nullable` next to a `$ref` | `StationCode`: `x-nullable` is ignored |
| `note`, `type: string` with no import | `string`, not validated |
| `updatedAt` | `strfmt.DateTime`, not validated |
| `contact`, with `noValidation: false` | `strfmt.Email`; `Validate` checks the email format |
| `fault` | `errorsext.Code` |

**2. A definition replaced by an external type** (`Site`, `Sites`, `SitesByRegion`, `Temperature`...)

No file is generated for `Site`: references use `where.Point`. `Sites` becomes `[]where.Point`, `OptionalSites`
`[]*where.Point`, `SitesByRegion` `map[string]map[string]where.Point`. Their `Validate` calls `Point.Validate` on
each value.

**3. Streams and interfaces** (`CameraSnapshot`, `RadarFeed`, `Shape`, `CheckedRegion`, `Outline`)

A stream (`format: binary`, or `hints.kind: stream`) and an interface (`hints.kind: interface`) are never pointers,
and are not validated. In `Outline`, `Validate` checks that each required interface is not `nil`. It also calls
`Region.Validate`, because `CheckedRegion` sets `noValidation: false`.

**4. Types without a `Validate` method** (`InstalledAt`, `LastSeen`, `Probe`, `Interval`...)

- `noValidation: true` skips a type such as `http.Request` or `time.Duration`, alone, in an array, a map or an
  object.
- `embedded: true` generates a struct that embeds the type: `InstalledAt` embeds `time.Time`.
- With `hints.nullable: true` too, `LastSeen` embeds `*time.Time`, and marshals a `nil` pointer as `null`.

**5. Kinds by `$ref`** (`Path`, `Labels`, `Battery`, `Survey`)

`hints.kind` tells the generator what an external type is: `array` (`geo.Path`), `map` (`geo.Labels`),
`primitive` (`go_units.Level`). `Survey` holds them in arrays and maps.

**6. A definition that is only a `$ref` to an external definition**

- `Pause`, a `$ref` to `Interval`, is an alias: `type Pause = timeext.Duration`.
- `Location`, a `$ref` to `Spot` (`hints.kind: object`), is a struct that embeds `geo.Point`.
- `Homepage`, a `$ref` to `WebPage` (`url.URL`, `noValidation: true`), embeds `url.URL` and does not validate it.

**7. `allOf` members** (`Mast`, `Beacon`)

`Mast` embeds `geo.Point` and `url.URL`, from two `$ref` members, and adds `Height`. `Beacon` embeds `geo.Point`
from an inline member.

**8. A base type and its subtypes** (`Instrument`, `Thermometer`, `Barometer`)

External types work in the properties of a base type (`CalibratedAt()`, `Zone()`) and of its subtypes.

**Operations**

| Operation | Body | Response |
|---|---|---|
| `PUT /sites` | `where.Point`, by `$ref` | `map[string]climate.Zone`, inline |
| `POST /temperatures` | `[]measure.Celsius`, inline | `map[string][]map[string]measure.Celsius`, inline |
| `GET /position` | | `geo.Point`, inline: the client `Payload` is a `geo.Point` |
| `POST /snapshots` | `[]byte`, a builtin type on a binary body | `[]byte` |
| `GET /snapshots/latest` | | `Snapshot`, a stream |

## Tuples

A tuple (`items` as an array, and `additionalItems`) is not valid in Swagger 2.0, so the tuples have their own spec,
[`tuples/swagger.yml`](tuples/swagger.yml), generated with `--skip-validation`:

- `Reading`: a `geo.Point`, a `go_units.Celsius`, then maps of `geo.Zone`;
- `ProbeTuple`: `http.Request` values, with `noValidation`;
- `Track`: a `geo.Labels` (kind `map`) and a `geo.Shape` (kind `interface`).

## Generate it

```shell
swagger generate server -A Weather -f swagger.yml
swagger generate client -A Weather -f swagger.yml
cd tuples && swagger generate model --skip-validation -f swagger.yml
go build ./...
```

## What you cannot do

- `x-go-type` on a query parameter, a path parameter or a response header: the generator ignores it.
- `embedded: true` on a property: the generator stops with `inline definitions embedded types are not supported`.
- A composite type other than `[]byte` without an import, such as `[]string`: declare a named type in a package of
  yours.
- Validations next to an `x-go-type`, such as `maximum` on `floor`, are not checked: check them in your `Validate`
  method. Validations on an array of external types, such as `maxItems` on `sensors`, are checked.

## Files

| File | Content |
|---|---|
| [`swagger.yml`](swagger.yml) | the spec of the server and the client |
| [`tuples/swagger.yml`](tuples/swagger.yml) | the spec of the tuples |
| [`models/station_types.go`](models/station_types.go) | the external types of the models package, hand-written |
| [`geo/`](geo), [`go-units/`](go-units), [`errors/`](errors), [`radar/`](radar) | the other external types, hand-written |

[doc-external-types]: https://goswagger.io/go-swagger/use-cases/codegen/models/external-types/
