# ETag revalidation

A server and a client generated from a spec where responses carry an `ETag`. The client keeps a copy of each product,
and asks the server to send it again only if it has changed:

1. The server answers `200` with the product and `ETag: "v1"`.
2. The client keeps the product with its ETag.
3. The next request carries `If-None-Match: "v1"`.
4. If the product has not changed, the server answers `304 Not Modified`, with no body, and the client uses its copy.

The spec has two `GET` operations:

| Operation | What the spec declares |
|---|---|
| `GET /products/{id}` | the `If-None-Match` parameter, the `ETag` header, and the `304` response |
| `GET /legacy/products/{id}` | only the `ETag` header. The server ignores `If-None-Match`, always sends the body, and its ETag lacks quotes |

`PUT /products/{id}` changes a product, and its ETag.

The client revalidates its copy in three ways:

| Method of `fetch.Fetcher` | How |
|---|---|
| `Declared` | sets the generated `IfNoneMatch` parameter, and detects the generated `*GetProductNotModified` error |
| `WithOption` | passes `client.WithRevalidation` from the runtime, and detects `client.ErrNotModified` |
| `Legacy` | the same, with the server that ignores `If-None-Match`. The option compares the ETag of the `200` with the one it sent, and skips the body when they match |

## Run it

```shell
go run ./cmd/catalog-server --port 8080

# in another terminal
go run ./demo
```

The demo gets the product three times in each way. The product changes before the third call:

```text
== declared in the spec
   status 200, price 30, from the copy: false
   status 304, price 30, from the copy: true
   status 200, price 40, from the copy: false
== WithRevalidation
   status 200, price 40, from the copy: false
   status 304, price 40, from the copy: true
   status 200, price 50, from the copy: false
== legacy server
   status 200, price 50, from the copy: false
   status 200, price 50, from the copy: true
   status 200, price 60, from the copy: false
```

With the legacy server, the second call still downloads the body, but the client does not decode it.

## What you write, and what is generated

| File | |
|---|---|
| `restapi/configure_catalog.go` | generated once, then edited: the handlers. `GetProduct` calls `etag.Match` and returns the generated `304` responder |
| `store/store.go` | written by hand: the products, with a version number that gives the ETag |
| `fetch/fetch.go` | written by hand: the three ways to revalidate, and the copies |
| `demo/main.go` | written by hand: calls a running server |

The runtime stores nothing and computes no ETag. `etag.Match` comes from `github.com/go-openapi/runtime/server-middleware/etag`,
and `client.WithRevalidation` from `github.com/go-openapi/runtime/client`. Both need go-openapi/runtime v0.35.0.

## Before you copy this

- Build the ETag from something that changes with the resource: a version number, an update time, or a hash of the content.
- Declare `If-None-Match` as a `string`. An array with `collectionFormat: csv` splits an ETag that contains a comma.
- Key the copies on everything that changes the response: the operation, its parameters, `Accept`, and the user.
- `client.WithRevalidation` writes to the `Revalidators` you pass: give each call its own copy.
- Skipping the body of a `200` saves the decoding, not always the download: Go 1.27 reads up to 256 KiB of an unread body,
  and `Runtime.EnableConnectionReuse` reads all of it.

## Generate the code

```shell
swagger generate server -A Catalog -f ./swagger.yml
swagger generate client -A Catalog -f ./swagger.yml
```
