---
title: "Custom formats"
weight: 3
description: "Add your own formats to swagger, with their Go types and their validation"
---

Your spec may use a `format` that go-swagger does not know. The **custom-formats** example gives a Go type to two of them: `sku`, a
string, and `price`, a number. The spec, the generated code and your handlers then all use the same rules.

{{% callout tip %}}
Source: [`custom-formats/`](https://github.com/go-swagger/examples/tree/master/custom-formats).
See also the go-swagger page on [custom formats](https://goswagger.io/go-swagger/use-cases/codegen/models/custom-formats/).
`swagger build` needs go-swagger v0.39.0, and the `go` command.
{{% /callout %}}

## The spec

{{< code file="custom-formats/swagger.yml" lang="yaml" region="article" >}}

A parameter can use a format too, with a default value and a minimum:

{{< code file="custom-formats/swagger.yml" lang="yaml" region="max-price" >}}

## The Go types

A string format needs three methods, `String`, `MarshalText` and `UnmarshalText`:

{{< code file="custom-formats/shop/sku.go" lang="go" region="sku" >}}

A number format has `MarshalJSON` and `UnmarshalJSON` instead, which write and read a JSON number. With `Cmp`, the generated code can
also check `minimum` and `maximum`:

{{< code file="custom-formats/shop/price.go" lang="go" region="price" >}}

## Build a swagger that has them

The package exports `RegisterFormats`:

{{< code file="custom-formats/shop/formats.go" lang="go" region="register" >}}

`swagger build` adds the package to a new `swagger`. Use it to validate the spec and to generate code:

```sh
swagger build --with ./shop -o bin/swagger-shop
bin/swagger-shop validate swagger.yml
bin/swagger-shop generate server -A Shop -f swagger.yml
bin/swagger-shop generate client -A Shop -f swagger.yml
```

If you set the `default` of `maxPrice` to `99.999`, validation fails: `maxPrice in query must be of type price: "99.999"`.

To build this `swagger` and generate the server with `go generate`, change the line in the configure file, which go-swagger writes only once:

{{< code file="custom-formats/restapi/configure_shop.go" lang="go" region="generate" >}}

## The generated code

The model has your types:

{{< code file="custom-formats/models/article.go" lang="go" lines="19-38" >}}

The handlers get values that are valid already:

{{< code file="custom-formats/restapi/configure_shop.go" lang="go" region="handlers" >}}

The server and the client register the formats with your validators, `IsSKU` and `IsPrice`. You have nothing to add in the configure file:

{{< code file="custom-formats/restapi/operations/shop_api.go" lang="go" lines="181-197" >}}

{{% callout note %}}
Generated code calls the validators by name, so they must be exported functions. `swagger build` stops with an error if one is a closure or a
method.
{{% /callout %}}

## Related

- [External types](../external-types/) — bind one schema to a Go type, with `x-go-type`.
- [Custom templates](../custom-templates/) — `swagger build` also adds functions for your templates.
