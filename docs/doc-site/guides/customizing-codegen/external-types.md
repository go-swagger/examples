---
title: "External types"
weight: 2
description: "Bind schemas to externally defined Go types"
---

By default, every schema in your spec becomes a generated Go type. `x-go-type` makes the generator use a Go type you
already have instead: a hand-written type, one from another package, or one of the standard library. The
**external-types** example builds the models of a network of weather stations this way.

{{% callout tip %}}
Source: [`external-types/`](https://github.com/go-swagger/examples/tree/master/external-types).
See also the go-swagger reference: [Use your own Go types](https://goswagger.io/go-swagger/use-cases/codegen/models/external-types/).
{{% /callout %}}

## The `x-go-type` extension

Attach `x-go-type` to a schema to name the Go type it should use, and the package to import it from. Here the
property `altitude` of a station uses `Altitude` from the package `geo`:

{{< code file="external-types/swagger.yml" lang="yaml" region="x-go-type" >}}

`import.package` gives the import path, and the optional `alias` the import name. The generator does not read the
package: it writes the type as given, and adds the import.

## The generated result

A definition bound to an external type generates no file. References to it use the external type. `Temperatures`
is an array of `Temperature`, which is a `Celsius` from the directory `go-units`. The generator names the import
after the directory, which is not a Go name, and writes `go_units`:

{{< code file="external-types/models/temperatures.go" lang="go" lines="14-20" >}}

The generated `Validate` calls `Celsius.Validate` on each item, so your type takes part in validation like a
generated model. A type without this method, such as `time.Duration`, needs `hints.noValidation: true`.

## What it covers

[`swagger.yml`](https://github.com/go-swagger/examples/tree/master/external-types/swagger.yml) has one section per
topic:

1. where the type comes from: the models package, another package, an alias, go-openapi `strfmt`, a builtin type,
   a package named `errors`; and when a field is a pointer;
2. a definition replaced by an external type, and arrays and maps of it;
3. streams and interfaces, required or not, with or without a `Validate` method;
4. types without a `Validate` method: `noValidation`, and `embedded: true`, nullable or not;
5. `hints.kind` `array`, `map` and `primitive`, by `$ref`, in arrays and maps;
6. a definition that is only a `$ref` to an external definition: an alias, or a struct that embeds it;
7. `allOf` members that are external types;
8. external types in a base type and its subtypes.

The operations use external types in bodies and responses, inline or by `$ref`, and a `[]byte` binary body.

{{% callout note %}}
Tuples (`items` as an array, and `additionalItems`) are not valid in Swagger 2.0. They have their own spec,
`external-types/tuples/swagger.yml`, generated with `--skip-validation`.
{{% /callout %}}

## Related

- [Custom formats](../custom-formats/) — give a Go type to a `format`, everywhere in the spec.
- [Custom templates](../custom-templates/) — reshape the generated code itself.
- [Generation flags](../generation-flags/) — control model/target packages.
