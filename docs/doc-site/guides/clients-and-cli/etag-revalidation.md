---
title: "ETag revalidation"
weight: 3
description: "Send If-None-Match, answer 304, and keep a copy of the response on the client"
---

A client that keeps a copy of a resource can ask the server to send it again only if it has changed. The server sends an
`ETag` with the resource. The client sends it back in `If-None-Match`, and the server answers `304 Not Modified`, with no
body, when the resource has not changed.

The **etag-revalidation** example does this with a generated server and client, in three ways: with the protocol declared in
the spec, with `client.WithRevalidation` when the spec declares nothing, and with a server that ignores `If-None-Match`.

{{% callout tip %}}
Source: [`etag-revalidation/`](https://github.com/go-swagger/examples/tree/master/etag-revalidation).
Generated with `swagger generate server` and `swagger generate client`, both with `--name Catalog --spec ./swagger.yml`.
The helpers need go-openapi/runtime v0.35.0.
{{% /callout %}}

## The spec

`GET /products/{id}` declares the `If-None-Match` parameter, the `ETag` header, and the `304` response:

{{< code file="etag-revalidation/swagger.yml" lang="yaml" region="declared" >}}

`GET /legacy/products/{id}` declares only the `ETag` header:

{{< code file="etag-revalidation/swagger.yml" lang="yaml" region="legacy" >}}

## The server

The handler compares `If-None-Match` with the current ETag of the product. `etag.Match` comes from the runtime: it accepts a
list of ETags, `*`, and the `W/` prefix of a weak ETag:

{{< code file="etag-revalidation/restapi/configure_catalog.go" lang="go" region="getProduct" >}}

The store builds the ETag from a version number, which changes with the product. The handler never hashes the body.

The legacy handler stands for a server that does not follow RFC 9110: it always sends the body, with an ETag that lacks quotes.

{{< code file="etag-revalidation/restapi/configure_catalog.go" lang="go" region="getLegacyProduct" >}}

## The client

The client keeps each product with the validators of the response it came from:

{{< code file="etag-revalidation/fetch/fetch.go" lang="go" region="cache" >}}

### With the protocol declared in the spec

Set the generated `IfNoneMatch` parameter. The generated client returns the declared `304` as an error:

{{< code file="etag-revalidation/fetch/fetch.go" lang="go" region="declared" >}}

### With `client.WithRevalidation`

When you don't control the spec, pass `client.WithRevalidation` to the operation, like any client option. It sends
`If-None-Match`, returns `client.ErrNotModified` on a `304`, and updates the `Revalidators` after a `200`:

{{< code file="etag-revalidation/fetch/fetch.go" lang="go" region="withOption" >}}

### With a server that ignores `If-None-Match`

The same option also compares the ETag of a `200` with the one it sent. When they match, it returns `client.ErrNotModified`
without decoding the body, even if the ETag lacks quotes:

{{< code file="etag-revalidation/fetch/fetch.go" lang="go" region="legacy" >}}

The body is still downloaded, unless it is large: Go 1.27 reads up to 256 KiB of an unread body to reuse the connection.

## Trying it

```sh
cd etag-revalidation
go run ./cmd/catalog-server --port 8080

# in another terminal
go run ./demo
```

The demo gets the product three times in each way, and changes it before the third call. The first two ways get
`200`, `304`, `200`. The legacy server answers `200` three times, and the client decodes only the first and the third body.

See the [runtime documentation](https://go-openapi.github.io/runtime/usage/client/revalidation/) for the rules of
`client.WithRevalidation` and for a custom option.
