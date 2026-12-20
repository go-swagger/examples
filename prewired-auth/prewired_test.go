// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package prewired tests the generated client against the generated server.
package prewired

import (
	"context"
	"crypto/x509/pkix"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/jessevdk/go-flags"

	"github.com/go-openapi/loads"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/runtime/client/credentials"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/examples/prewired-auth/auth"
	"github.com/go-swagger/examples/prewired-auth/client"
	"github.com/go-swagger/examples/prewired-auth/client/operations"
	"github.com/go-swagger/examples/prewired-auth/models"
	"github.com/go-swagger/examples/prewired-auth/pki"
	"github.com/go-swagger/examples/prewired-auth/restapi"
	serverops "github.com/go-swagger/examples/prewired-auth/restapi/operations"
)

// testServer is the generated server, with the certificates of the example.
type testServer struct {
	url   string
	host  string
	certs string
}

func newServer(t *testing.T) *testServer {
	t.Helper()

	certs := t.TempDir()
	require.NoError(t, pki.Write(certs, auth.DemoCarrier()))

	return startServer(t, certs, filepath.Join(certs, pki.CACert))
}

// startServer starts a server that accepts the client certificates signed by ca.
func startServer(t *testing.T, certs, ca string) *testServer {
	t.Helper()

	doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
	require.NoError(t, err)
	server := restapi.NewServer(serverops.NewParcelsAPI(doc))
	server.Host = "localhost"
	server.TLSCertificate = flags.Filename(filepath.Join(certs, pki.ServerCert))
	server.TLSCertificateKey = flags.Filename(filepath.Join(certs, pki.ServerKey))
	server.TLSCACertificate = flags.Filename(ca)
	server.GracefulTimeout = time.Second
	server.ConfigureAPI()
	require.NoError(t, server.Listen())

	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	t.Cleanup(func() {
		assert.NoError(t, server.Shutdown())
		assert.NoError(t, <-done)
	})

	host := net.JoinHostPort("localhost", strconv.Itoa(server.TLSPort))

	return &testServer{url: "https://" + host, host: host, certs: certs}
}

// httpClient trusts the server. It has the certificate of the carrier found in carrierCerts, unless this is empty.
func (s *testServer) httpClient(t *testing.T, carrierCerts string) *http.Client {
	t.Helper()

	opts := httptransport.TLSClientOptions{CA: filepath.Join(s.certs, pki.CACert)}
	if carrierCerts != "" {
		opts.Certificate = filepath.Join(carrierCerts, pki.CarrierCert)
		opts.Key = filepath.Join(carrierCerts, pki.CarrierKey)
	}
	httpClient, err := httptransport.TLSClient(opts)
	require.NoError(t, err)
	t.Cleanup(httpClient.CloseIdleConnections)

	return httpClient
}

func newClient(t *testing.T, ts *testServer, with client.Authentication) operations.ClientService {
	t.Helper()

	return newClientWith(ts, ts.httpClient(t, ""), with)
}

func newClientWith(ts *testServer, httpClient *http.Client, with client.Authentication) operations.ClientService {
	transport := httptransport.NewWithClient(ts.host, client.DefaultBasePath, client.DefaultSchemes, httpClient)

	return client.New(client.NewAuthTransport(transport, with), nil).Operations
}

func app(t *testing.T, ts *testServer, opts ...client.OAuth2Option) *credentials.Cache[credentials.Token] {
	t.Helper()

	cfg := client.PartnerAppClientCredentials(auth.DemoClientID, auth.DemoClientSecret, opts...)
	cfg.TokenURL = ts.url + "/oauth/token"
	cfg.HTTPClient = ts.httpClient(t, "")

	return credentials.New(credentials.ClientCredentials(cfg))
}

func move(api operations.ClientService, id string) (*operations.MoveParcelOK, error) {
	body := &models.Move{Location: new("Geneva")}

	return api.MoveParcel(operations.NewMoveParcelParams().WithID(id).WithMove(body), nil)
}

func send(api operations.ClientService) (*operations.SendParcelCreated, error) {
	parcel := &models.Parcel{Recipient: new("Carol")}

	return api.SendParcel(operations.NewSendParcelParams().WithParcel(parcel), nil)
}

func TestNoCredential(t *testing.T) {
	api := newClient(t, newServer(t), client.Authentication{})

	_, err := api.GetStatus(operations.NewGetStatusParams())
	require.NoError(t, err)

	tracked, err := api.TrackParcel(operations.NewTrackParcelParams().WithID("p1"), nil)
	require.NoError(t, err)
	assert.EqualT(t, "hidden", *tracked.Payload.Recipient)

	_, err = api.ListParcels(operations.NewListParcelsParams(), nil)
	require.ErrorContains(t, err, "no credential set")
}

func TestCustomer(t *testing.T) {
	api := newClient(t, newServer(t), client.Authentication{
		Customer:    credentials.Static(credentials.UserPassword{Username: auth.DemoUser, Password: auth.DemoPassword}),
		TrackingKey: credentials.Static(auth.DemoTrackingKey),
	})

	list, err := api.ListParcels(operations.NewListParcelsParams(), nil)
	require.NoError(t, err)
	assert.Len(t, list.Payload, 1)

	tracked, err := api.TrackParcel(operations.NewTrackParcelParams().WithID("p1"), nil)
	require.NoError(t, err)
	assert.EqualT(t, "Bob", *tracked.Payload.Recipient)
}

func TestPartner(t *testing.T) {
	ts := newServer(t)

	t.Run("should send a parcel with the token and the key", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{
			PartnerApp: app(t, ts, client.WithOAuth2Scopes(auth.ScopeWrite)),
			PartnerKey: credentials.Static(auth.DemoPartnerKey),
		})
		sent, err := send(api)
		require.NoError(t, err)
		assert.EqualT(t, "acme", sent.Payload.Sender)
	})

	t.Run("should not send a parcel without the scope", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{
			PartnerApp: app(t, ts),
			PartnerKey: credentials.Static(auth.DemoPartnerKey),
		})
		_, err := api.ListParcels(operations.NewListParcelsParams(), nil)
		require.NoError(t, err)

		_, err = send(api)
		requireStatus(t, err, http.StatusForbidden)
	})

	t.Run("should not send a parcel with a wrong key", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{
			PartnerApp: app(t, ts, client.WithOAuth2Scopes(auth.ScopeWrite)),
			PartnerKey: credentials.Static("wrong"),
		})
		_, err := send(api)
		requireStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("should not send a parcel without the key", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{PartnerApp: app(t, ts, client.WithOAuth2Scopes(auth.ScopeWrite))})
		_, err := send(api)
		require.ErrorContains(t, err, "no credential set")
	})
}

func TestSession(t *testing.T) {
	ts := newServer(t)
	httpClient := ts.httpClient(t, "")

	logins := 0
	login := func(password string) *credentials.Cache[string] {
		return credentials.New(credentials.SessionCookie(auth.SessionCookie, credentials.SessionConfig{
			HTTPClient: httpClient,
			NewRequest: func(ctx context.Context) (*http.Request, error) {
				logins++
				req, err := http.NewRequestWithContext(ctx, http.MethodPost, ts.url+client.DefaultBasePath+"/session", nil)
				if err != nil {
					return nil, err
				}
				req.SetBasicAuth(auth.DemoUser, password)

				return req, nil
			},
		}))
	}

	t.Run("should log in once for several calls", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{Session: login(auth.DemoPassword)})
		for range 2 {
			list, err := api.ListParcels(operations.NewListParcelsParams(), nil)
			require.NoError(t, err)
			assert.Len(t, list.Payload, 1)
		}
		assert.EqualT(t, 1, logins)
	})

	t.Run("should not log in with a wrong password", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{Session: login("wrong")})
		_, err := api.ListParcels(operations.NewListParcelsParams(), nil)
		require.ErrorContains(t, err, "401")
	})

	t.Run("should not accept an unknown session", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{Session: credentials.Static("unknown")})
		_, err := api.ListParcels(operations.NewListParcelsParams(), nil)
		requireStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("should set a cookie that scripts and other sites cannot use", func(t *testing.T) {
		api := newClient(t, ts, client.Authentication{
			Customer: credentials.Static(credentials.UserPassword{Username: auth.DemoUser, Password: auth.DemoPassword}),
		})
		response, err := api.Login(operations.NewLoginParams(), nil)
		require.NoError(t, err)
		cookie, err := http.ParseSetCookie(response.SetCookie)
		require.NoError(t, err)
		assert.EqualT(t, auth.SessionCookie, cookie.Name)
		assert.TrueT(t, cookie.HttpOnly)
		assert.TrueT(t, cookie.Secure)
		assert.EqualT(t, http.SameSiteStrictMode, cookie.SameSite)
	})
}

func TestCarrier(t *testing.T) {
	ts := newServer(t)
	withCertificate := client.Authentication{Carrier: true}

	t.Run("should move a parcel with the certificate", func(t *testing.T) {
		api := newClientWith(ts, ts.httpClient(t, ts.certs), withCertificate)
		moved, err := move(api, "p1")
		require.NoError(t, err)
		assert.EqualT(t, "Geneva", moved.Payload.Location)

		_, err = move(api, "unknown")
		requireStatus(t, err, http.StatusNotFound)
	})

	t.Run("should not move a parcel without a certificate", func(t *testing.T) {
		_, err := move(newClient(t, ts, client.Authentication{}), "p1")
		require.ErrorContains(t, err, "no credential set")

		// the client says that it has a certificate, but its connection has none
		_, err = move(newClient(t, ts, withCertificate), "p1")
		requireStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("should not accept a certificate with another subject", func(t *testing.T) {
		// this server accepts the authority of the stranger
		others := t.TempDir()
		require.NoError(t, pki.Write(others, pkix.Name{CommonName: "stranger"}))
		ts := startServer(t, ts.certs, filepath.Join(others, pki.CACert))
		_, err := move(newClientWith(ts, ts.httpClient(t, others), withCertificate), "p1")
		requireStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("should refuse the connection with a certificate of another authority", func(t *testing.T) {
		others := t.TempDir()
		require.NoError(t, pki.Write(others, auth.DemoCarrier()))
		_, err := move(newClientWith(ts, ts.httpClient(t, others), withCertificate), "p1")
		require.Error(t, err)
		var coder interface{ Code() int }
		require.FalseT(t, errors.As(err, &coder), "the server should not answer: %v", err)
	})

	t.Run("should not ask for a certificate without an authority", func(t *testing.T) {
		ts := startServer(t, ts.certs, "")
		_, err := move(newClientWith(ts, ts.httpClient(t, ts.certs), withCertificate), "p1")
		requireStatus(t, err, http.StatusUnauthorized)
	})
}

// TestAuthInfo passes a credential to the call: it replaces those of the client.
func TestAuthInfo(t *testing.T) {
	api := newClient(t, newServer(t), client.Authentication{})

	_, err := api.ListParcels(operations.NewListParcelsParams(), httptransport.BasicAuth(auth.DemoUser, auth.DemoPassword))
	require.NoError(t, err)

	_, err = api.ListParcels(operations.NewListParcelsParams(), httptransport.BasicAuth(auth.DemoUser, "wrong"))
	requireStatus(t, err, http.StatusUnauthorized)
}

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()

	var coder interface{ Code() int }
	require.ErrorAs(t, err, &coder)
	require.EqualT(t, status, coder.Code())
}
