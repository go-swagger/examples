---
title: "Pre-wired auth"
weight: 4
description: "Server and client generated with --with-auth, for six security schemes"
---

With `--with-auth`, go-swagger generates the authentication code of the server and of the client. The **prewired-auth**
example uses both, for a spec with six security schemes: basic, a session cookie, two API keys, OAuth2 client credentials,
and a client certificate.

{{% callout tip %}}
Source: [`prewired-auth/`](https://github.com/go-swagger/examples/tree/master/prewired-auth).
Generated with `swagger generate server` and `swagger generate client`, both with
`--name Parcels --spec ./swagger.yml --principal models.Principal --with-auth`. The flag needs go-swagger v0.38.0.
{{% /callout %}}

## The spec

{{< code file="prewired-auth/swagger.yml" lang="yaml" region="schemes" >}}

Swagger 2.0 can declare neither a cookie nor a client certificate. The extensions `x-go-cookie` and `x-go-client-cert` do it, on
an API key in a header.

The operations combine these schemes: public, one **or** the other, one **and** the other, and optional.

{{< code file="prewired-auth/swagger.yml" lang="yaml" region="security" >}}

## The server

The generated `auth_parcels.go` declares `Authentication`, with one function for each scheme. You write these functions, and
pass them to `configureAuth`:

{{< code file="prewired-auth/restapi/configure_parcels.go" lang="go" region="wiring" >}}

`security.StaticKeys` comes from the runtime. It looks an API key up in a fixed set, in constant time.

The function for the basic scheme checks the password against a bcrypt hash:

{{< code file="prewired-auth/auth/accounts.go" lang="go" region="check-customer" >}}

The function for the OAuth2 scheme returns the scopes granted to the token. The generated code compares them with those
that the operation requires, and returns a 403 if one is missing:

{{< code file="prewired-auth/auth/issuer.go" lang="go" region="check-token" >}}

`GET /parcels/{id}` also accepts requests without a credential. The handler then gets a nil principal:

{{< code file="prewired-auth/restapi/configure_parcels.go" lang="go" region="optional" >}}

### The session cookie

The server reads the cookie `sid`, and passes its value to `Session`. It does not set the cookie: an operation of your spec does.
Here, `POST /session` requires the basic scheme, and returns the cookie:

{{< code file="prewired-auth/restapi/configure_parcels.go" lang="go" region="login" >}}

{{< code file="prewired-auth/auth/sessions.go" lang="go" region="session" >}}

### The client certificate

`security.StaticSubjects` comes from the runtime. It finds the principal from the subject of the certificate.

With the flag `--tls-ca`, the generated server requires a certificate from every client. Only the carriers have one here, so
`configureTLS` makes it optional:

{{< code file="prewired-auth/restapi/configure_parcels.go" lang="go" region="tls" >}}

## The client

The generated `parcels_auth.go` declares another `Authentication`, with one credential for each scheme. Set those you have:

{{< code file="prewired-auth/demo/main.go" lang="go" region="credentials" >}}

With the default HTTP client, pass it to `NewHTTPClientWithAuth`. This example needs its own HTTP client, which trusts the demo
authority, so it wraps the transport with `NewAuthTransport`:

{{< code file="prewired-auth/demo/main.go" lang="go" region="new-client" >}}

Each operation then sends only the credentials it requires, and the calls pass `nil`:

{{< code file="prewired-auth/demo/main.go" lang="go" region="calls" >}}

If a credential is missing, the call returns an error and sends nothing.

### Log in

`credentials.SessionCookie` sends the login request when an operation needs the cookie. The client keeps the cookie until it
expires, then logs in again:

{{< code file="prewired-auth/demo/main.go" lang="go" region="session" >}}

### Present a certificate

The certificate belongs to the connection, so it goes on the HTTP client. `Carrier: true` tells the operations that they can use
it:

{{< code file="prewired-auth/demo/main.go" lang="go" region="client-cert" >}}

## Trying it

```sh
cd prewired-auth
go run ./gencerts
go run ./cmd/parcels-server --tls-port 8443 \
  --tls-certificate certs/server.crt --tls-key certs/server.key --tls-ca certs/ca.crt

# in another terminal
go run ./demo
```

The demo calls the operations with six clients: without a credential, as a customer with a password or with a session, as a
partner with and without the scope `parcels:write`, and as a carrier.

{{% callout warning %}}
The credentials are constants, and the token server and the certificate authority are stand-ins, so that the example runs on its own. See the
[README](https://github.com/go-swagger/examples/tree/master/prewired-auth#before-you-copy-this) before you copy it.
{{% /callout %}}

## Related

- [Composed auth](../composed-auth/) — the same kind of requirements, wired by hand.
- [OAuth2 access code](../oauth2-access-code/) — a login in the browser.
