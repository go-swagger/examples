# Custom formats

A server and a client that use two Go types of our own, for two formats that go-swagger does not know:

| In the spec | Go type | Values |
|---|---|---|
| `type: string, format: sku` | `shop.SKU` | `TEA-0042` |
| `type: number, format: price` | `shop.Price` | an exact number of cents, such as `12.50` |

The package [`shop`](shop) declares both types, and registers them in `RegisterFormats`. `swagger build` adds this package to a new
`swagger`, which needs no configuration file. `swagger build` needs go-swagger v0.39.0, and the `go` command.

## Generate it

```shell
swagger build --with ./shop -o bin/swagger-shop
bin/swagger-shop generate server -A Shop -f swagger.yml
bin/swagger-shop generate client -A Shop -f swagger.yml
```

`go generate ./restapi` runs the first two commands.

## See the validation

Set the `default` of `maxPrice` to `99.999` in `swagger.yml`. The new `swagger` rejects it, because a price has 2 decimals at most:

```shell
$ bin/swagger-shop validate swagger.yml
The swagger spec at "swagger.yml" is invalid against swagger specification 2.0.
See errors below:
- default value for maxPrice in query does not validate its schema
- maxPrice in query must be of type price: "99.999"
```

The original `swagger` accepts it, with a warning: it does not know the format `price`.

## Run it

```shell
go run ./cmd/shop-server --port 8080
```

```shell
curl -i localhost:8080/api/articles -H 'Content-Type: application/json' -d '{"sku":"TEA-0042","name":"Sencha","price":12.5}'
curl -i localhost:8080/api/articles/TEA-0042
curl -i 'localhost:8080/api/articles?maxPrice=20'
```

These requests fail:

```shell
curl -i localhost:8080/api/articles -H 'Content-Type: application/json' -d '{"sku":"TEA-42","name":"Sencha","price":12.5}'
curl -i localhost:8080/api/articles -H 'Content-Type: application/json' -d '{"sku":"TEA-0042","name":"Sencha","price":12.505}'
curl -i 'localhost:8080/api/articles?maxPrice=0'
```

## Files

| File | Content |
|---|---|
| [`shop/`](shop) | the Go types and `RegisterFormats`, hand-written |
| [`restapi/configure_shop.go`](restapi/configure_shop.go) | the handlers, hand-written |
| [`store/`](store) | the articles, in memory, hand-written |
| [`custom_formats_test.go`](custom_formats_test.go) | the generated client calls the generated server |
