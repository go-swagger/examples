// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command demo calls the server of this example with several clients, which hold different credentials.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path/filepath"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/runtime/client/credentials"

	"github.com/go-swagger/examples/prewired-auth/auth"
	"github.com/go-swagger/examples/prewired-auth/client"
	"github.com/go-swagger/examples/prewired-auth/client/operations"
	"github.com/go-swagger/examples/prewired-auth/models"
	"github.com/go-swagger/examples/prewired-auth/pki"
)

func main() {
	server := flag.String("server", "https://localhost:8443", "the URL of the server")
	certs := flag.String("certs", "certs", "the directory of the certificates")
	flag.Parse()

	base, err := url.Parse(*server)
	if err != nil {
		log.Fatal(err)
	}
	if base.Host == "" {
		log.Fatal(errors.New("-server must be a URL, such as https://localhost:8443"))
	}

	// the authority of the example signed the certificate of the server
	ca := filepath.Join(*certs, pki.CACert)
	tlsClient, err := httptransport.TLSClient(httptransport.TLSClientOptions{CA: ca})
	if err != nil {
		log.Fatal(err)
	}

	// snippet:client-cert
	// The certificate belongs to the connection: set it on the HTTP client, with its private key.
	carrierClient, err := httptransport.TLSClient(httptransport.TLSClientOptions{
		CA:          ca,
		Certificate: filepath.Join(*certs, pki.CarrierCert),
		Key:         filepath.Join(*certs, pki.CarrierKey),
	})
	// endsnippet:client-cert
	if err != nil {
		log.Fatal(err)
	}

	for _, user := range []struct {
		name       string
		httpClient *http.Client
		auth       client.Authentication
	}{
		{"no credential", tlsClient, client.Authentication{}},
		{"customer, password", tlsClient, customer()},
		{"customer, session", tlsClient, customerSession(base, tlsClient)},
		{"partner, default scopes", tlsClient, partnerApp(base, tlsClient)},
		{"partner, read and write", tlsClient, partnerApp(base, tlsClient, client.WithOAuth2Scopes(auth.ScopeRead, auth.ScopeWrite))},
		{"carrier", carrierClient, carrier()},
	} {
		fmt.Printf("== %s\n", user.name)
		call(newClient(base, user.httpClient, user.auth))
	}
}

// snippet:new-client

// newClient builds the transport, to use an HTTP client that trusts the authority of the example.
//
// With the default HTTP client, client.NewHTTPClientWithAuth(nil, nil, authentication) is enough.
func newClient(base *url.URL, httpClient *http.Client, authentication client.Authentication) *client.Parcels {
	transport := httptransport.NewWithClient(base.Host, client.DefaultBasePath, []string{base.Scheme}, httpClient)

	return client.New(client.NewAuthTransport(transport, authentication), nil)
}

// endsnippet:new-client

// snippet:credentials

// customer has a password, and the key that shows the recipient of a parcel.
func customer() client.Authentication {
	return client.Authentication{
		Customer:    credentials.Static(credentials.UserPassword{Username: auth.DemoUser, Password: auth.DemoPassword}),
		TrackingKey: credentials.Static(auth.DemoTrackingKey),
	}
}

// partnerApp has the key of the partner, and gets an access token when an operation needs one.
//
// The client keeps the token until it expires.
func partnerApp(base *url.URL, httpClient *http.Client, opts ...client.OAuth2Option) client.Authentication {
	cfg := client.PartnerAppClientCredentials(auth.DemoClientID, auth.DemoClientSecret, opts...)
	cfg.TokenURL = base.JoinPath("/oauth/token").String() // the spec has the URL for localhost:8443
	cfg.HTTPClient = httpClient

	return client.Authentication{
		PartnerKey: credentials.Static(auth.DemoPartnerKey),
		PartnerApp: credentials.New(credentials.ClientCredentials(cfg)),
	}
}

// carrier has a certificate, set on its HTTP client. Carrier tells the operations that they can use it.
func carrier() client.Authentication {
	return client.Authentication{Carrier: true}
}

// endsnippet:credentials

// snippet:session

// customerSession logs in when an operation needs the session cookie, and keeps the cookie until it expires.
func customerSession(base *url.URL, httpClient *http.Client) client.Authentication {
	login := func(ctx context.Context) (*http.Request, error) {
		loginURL := base.JoinPath(client.DefaultBasePath, "session").String()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, loginURL, nil)
		if err != nil {
			return nil, err
		}
		req.SetBasicAuth(auth.DemoUser, auth.DemoPassword)

		return req, nil
	}

	return client.Authentication{
		Session: credentials.New(credentials.SessionCookie(auth.SessionCookie, credentials.SessionConfig{
			NewRequest: login,
			HTTPClient: httpClient,
		})),
	}
}

// endsnippet:session

// snippet:calls

// call runs the operations. No call passes a credential: the client picks those that the operation requires.
func call(api *client.Parcels) {
	status, err := api.Operations.GetStatus(operations.NewGetStatusParams())
	report("status", status, err)

	list, err := api.Operations.ListParcels(operations.NewListParcelsParams(), nil)
	report("list", list, err)

	parcel := &models.Parcel{Recipient: new("Carol")}
	sent, err := api.Operations.SendParcel(operations.NewSendParcelParams().WithParcel(parcel), nil)
	report("send", sent, err)

	move := &models.Move{Location: new("Geneva")}
	moved, err := api.Operations.MoveParcel(operations.NewMoveParcelParams().WithID("p1").WithMove(move), nil)
	report("move", moved, err)

	tracked, err := api.Operations.TrackParcel(operations.NewTrackParcelParams().WithID("p1"), nil)
	report("track", tracked, err)
}

// endsnippet:calls

func report(name string, response fmt.Stringer, err error) {
	if err != nil {
		fmt.Printf("%-7s error: %v\n", name, err)

		return
	}
	fmt.Printf("%-7s %v\n", name, response)
}
