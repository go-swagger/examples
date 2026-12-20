# Pre-wired authentication

A server and a client generated with `--with-auth`, from a spec with six security schemes:

| Scheme | Type | Who uses it |
|---|---|---|
| `customer` | `basic` | a customer, with a user and a password |
| `session` | `apiKey` with `x-go-cookie`, in the cookie `sid` | the same customer, once logged in |
| `partnerApp` | `oauth2`, `flow: application` | the application of a partner, with a token that has scopes |
| `partnerKey` | `apiKey`, in a header | the same partner |
| `trackingKey` | `apiKey`, in the query | a tracking page |
| `carrier` | `apiKey` with `x-go-client-cert` | a carrier, with the certificate of its TLS connection |

| Operation | `security` in the spec |
|---|---|
| `GET /status` | public |
| `POST /session` | `customer`: the response sets the cookie |
| `GET /parcels` | `session`, or `customer`, or `partnerApp` with the scope `parcels:read` |
| `POST /parcels` | `partnerApp` with the scope `parcels:write`, and `partnerKey` |
| `GET /parcels/{id}` | `trackingKey`, or nothing: the recipient is then hidden |
| `PUT /parcels/{id}/location` | `carrier` |

## Run it

The server uses HTTPS only, so create the certificates first. `gencerts` writes them to `certs/`:

```shell
go run ./gencerts
go run ./cmd/parcels-server --tls-port 8443 \
  --tls-certificate certs/server.crt --tls-key certs/server.key --tls-ca certs/ca.crt

# in another terminal
go run ./demo
```

The demo calls the operations with six clients, which hold different credentials. For three of them:

```text
== customer, session
status  [GET /status][200] getStatusOK {"status":"up"}
list    [GET /parcels][200] listParcelsOK [{"id":"p1","location":"Lyon","recipient":"Bob","sender":"alice"}]
send    error: POST /parcels: no credential set for its security requirements [["partnerApp" "partnerKey"]]: set them in Authentication, or pass an authInfo
move    error: PUT /parcels/{id}/location: no credential set for its security requirements [["carrier"]]: set them in Authentication, or pass an authInfo
track   [GET /parcels/{id}][200] trackParcelOK {"id":"p1","location":"Lyon","recipient":"hidden"}
== partner, default scopes
status  [GET /status][200] getStatusOK {"status":"up"}
list    [GET /parcels][200] listParcelsOK [{"id":"p1","location":"Lyon","recipient":"Bob","sender":"alice"}]
send    error: [POST /parcels][403] sendParcel default {"code":403,"message":"missing scope: parcels:write"}
move    error: PUT /parcels/{id}/location: no credential set for its security requirements [["carrier"]]: set them in Authentication, or pass an authInfo
track   [GET /parcels/{id}][200] trackParcelOK {"id":"p1","location":"Lyon","recipient":"hidden"}
== carrier
status  [GET /status][200] getStatusOK {"status":"up"}
list    error: GET /parcels: no credential set for its security requirements [["session"] ["customer"] ["partnerApp"]]: set them in Authentication, or pass an authInfo
send    error: POST /parcels: no credential set for its security requirements [["partnerApp" "partnerKey"]]: set them in Authentication, or pass an authInfo
move    [PUT /parcels/{id}/location][200] moveParcelOK {"id":"p1","location":"Geneva","recipient":"Bob","sender":"alice"}
track   [GET /parcels/{id}][200] trackParcelOK {"id":"p1","location":"Geneva","recipient":"hidden"}
```

## What you write, and what is generated

| File | |
|---|---|
| `restapi/auth_parcels.go` | generated: the type `Authentication` of the server, and `configureAuth` |
| `client/parcels_auth.go` | generated: the type `Authentication` of the client, `NewHTTPClientWithAuth`, `NewAuthTransport`, `PartnerAppClientCredentials` |
| `restapi/configure_parcels.go` | generated once, then edited: passes the functions of `auth` to `configureAuth`, opens the sessions, and makes the client certificate optional in `configureTLS` |
| `auth/accounts.go` | written by hand: checks the password, and has the API keys and the carriers |
| `auth/sessions.go` | written by hand: keeps the sessions in memory, and makes the cookie |
| `auth/issuer.go` | written by hand: a small OAuth2 server, so that the example runs on its own |
| `pki/pki.go`, `gencerts/` | written by hand: a small certificate authority, so that the example runs on its own |
| `demo/main.go` | written by hand: sets the credentials of each client once |

On the server, the functions only answer "who is this?". The generated code compares the scopes of the token with those of
the operation, and returns the 403.

On the client, each operation sends only the credentials that its `security` requires. The client gets the OAuth2 token
when an operation needs it, and keeps it until it expires. It does the same with the session: it logs in, then keeps the
cookie.

The certificate belongs to the connection. Set it on the HTTP client, and set `Carrier` to `true` in `Authentication`, so that
the operations know they can use it.

## Before you copy this

- The credentials are constants so that the example runs. Read yours from the environment or from a vault.
- `auth/accounts.go` checks the password against a bcrypt hash. Store the hash of each user in your database, and never the
  password.
- `auth/issuer.go` is not a real authorization server: use yours, and check its tokens in the function `PartnerApp`.
- When an operation requires two schemes, the handler gets the principal of one of them, and the order is not defined. Here,
  `partnerApp` and `partnerKey` both give the partner `acme`.
- `pki/pki.go` is not a real certificate authority, and the server does not check if a certificate was revoked.
- Keep the check of `ClientCAs` in `configureTLS`: without `--tls-ca`, Go would accept a certificate signed by any public
  authority.
- The sessions are in memory: a restart closes them, and two servers do not share them. Add an operation to log out.
- Browsers send cookies with requests that come from other sites. The cookie has `SameSite=Strict` to prevent this.
- Keep HTTPS: every one of these credentials except the certificate can be read on a plain HTTP connection.

## Generate the code

```shell
swagger generate server -A Parcels -P models.Principal -f ./swagger.yml --with-auth
swagger generate client -A Parcels -P models.Principal -f ./swagger.yml --with-auth
```

`--with-auth` needs go-swagger v0.38.0.
