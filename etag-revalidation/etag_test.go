// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package etagrevalidation tests the generated client against the generated server.
package etagrevalidation

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/go-openapi/loads"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/examples/etag-revalidation/client"
	"github.com/go-swagger/examples/etag-revalidation/client/operations"
	"github.com/go-swagger/examples/etag-revalidation/fetch"
	"github.com/go-swagger/examples/etag-revalidation/models"
	"github.com/go-swagger/examples/etag-revalidation/restapi"
	serverops "github.com/go-swagger/examples/etag-revalidation/restapi/operations"
)

const tagV1 = `"v1"`

// recorder records the status code and the request headers of each call.
type recorder struct {
	next http.RoundTripper

	mu          sync.Mutex
	statuses    []int
	ifNoneMatch []string
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.next.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if req.Method == http.MethodGet {
		r.statuses = append(r.statuses, resp.StatusCode)
		r.ifNoneMatch = append(r.ifNoneMatch, req.Header.Get("If-None-Match"))
	}

	return resp, nil
}

// newClient starts a server with the product "p1", and returns a client of this server.
func newClient(t *testing.T) (operations.ClientService, *recorder) {
	t.Helper()

	doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
	require.NoError(t, err)
	server := restapi.NewServer(serverops.NewCatalogAPI(doc))
	server.EnabledListeners = []string{"http"}
	server.Host = "localhost"
	server.GracefulTimeout = time.Second
	server.ConfigureAPI()
	require.NoError(t, server.Listen())

	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	t.Cleanup(func() {
		assert.NoError(t, server.Shutdown())
		assert.NoError(t, <-done)
	})

	rec := &recorder{next: http.DefaultTransport}
	transport := httptransport.New(net.JoinHostPort("localhost", strconv.Itoa(server.Port)), client.DefaultBasePath, client.DefaultSchemes)
	transport.Transport = rec

	return client.New(transport, nil).Operations, rec
}

func setPrice(t *testing.T, api operations.ClientService, price float64) {
	t.Helper()

	product := &models.Product{Name: new("Kettle"), Price: &price}
	_, err := api.UpdateProduct(operations.NewUpdateProductParams().WithID("p1").WithProduct(product))
	require.NoError(t, err)
}

func TestRevalidation(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		get         func(*fetch.Fetcher, string) (fetch.Result, error)
		statuses    []int
		ifNoneMatch []string
	}{
		{
			name:        "declared in the spec",
			get:         (*fetch.Fetcher).Declared,
			statuses:    []int{http.StatusOK, http.StatusNotModified, http.StatusOK},
			ifNoneMatch: []string{"", tagV1, tagV1},
		},
		{
			name:        "WithRevalidation",
			get:         (*fetch.Fetcher).WithOption,
			statuses:    []int{http.StatusOK, http.StatusNotModified, http.StatusOK},
			ifNoneMatch: []string{"", tagV1, tagV1},
		},
		{
			name:        "WithRevalidation, server that ignores If-None-Match",
			get:         (*fetch.Fetcher).Legacy,
			statuses:    []int{http.StatusOK, http.StatusOK, http.StatusOK},
			ifNoneMatch: []string{"", "v1", "v1"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api, rec := newClient(t)
			f := fetch.New(api)

			prices := make([]float64, 0, 3)
			fromCache := make([]bool, 0, 3)
			for call := range 3 {
				if call == 2 {
					setPrice(t, api, 35)
				}

				res, err := tc.get(f, "p1")
				require.NoError(t, err)

				prices = append(prices, *res.Product.Price)
				fromCache = append(fromCache, res.FromCache)
			}

			assert.Equal(t, tc.statuses, rec.statuses)
			assert.Equal(t, tc.ifNoneMatch, rec.ifNoneMatch)
			assert.Equal(t, []float64{30, 30, 35}, prices)
			assert.Equal(t, []bool{false, true, false}, fromCache)
		})
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()
	api, _ := newClient(t)

	_, err := fetch.New(api).Declared("unknown")
	_, notFound := errors.AsType[*operations.GetProductNotFound](err)
	assert.True(t, notFound)
}
