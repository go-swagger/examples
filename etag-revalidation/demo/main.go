// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command demo gets a product three times with each way to revalidate a copy: before a change, then after a change.
//
// Start the server first:
//
//	go run ./cmd/catalog-server --port 8080
package main

import (
	"flag"
	"log"
	"net/http"

	httptransport "github.com/go-openapi/runtime/client"

	"github.com/go-swagger/examples/etag-revalidation/client"
	"github.com/go-swagger/examples/etag-revalidation/client/operations"
	"github.com/go-swagger/examples/etag-revalidation/fetch"
	"github.com/go-swagger/examples/etag-revalidation/models"
)

const (
	productID = "p1"
	priceStep = 10
)

func main() {
	host := flag.String("host", "localhost:8080", "host and port of the catalog server")
	flag.Parse()

	transport := httptransport.New(*host, client.DefaultBasePath, client.DefaultSchemes)
	statuses := &statusLogger{next: http.DefaultTransport}
	transport.Transport = statuses
	api := client.New(transport, nil).Operations

	price := 30.0
	for _, way := range []struct {
		name string
		get  func(*fetch.Fetcher, string) (fetch.Result, error)
	}{
		{"declared in the spec", (*fetch.Fetcher).Declared},
		{"WithRevalidation", (*fetch.Fetcher).WithOption},
		{"legacy server", (*fetch.Fetcher).Legacy},
	} {
		log.Printf("== %s", way.name)
		f := fetch.New(api)

		for call := range 3 {
			if call == 2 {
				price += priceStep // the product changes before the third call
				setPrice(api, price)
			}

			res, err := way.get(f, productID)
			if err != nil {
				log.Fatal(err)
			}

			log.Printf("   status %d, price %v, from the copy: %v", statuses.last, *res.Product.Price, res.FromCache)
		}
	}
}

func setPrice(api operations.ClientService, price float64) {
	product := &models.Product{Name: new("Kettle"), Price: &price}
	if _, err := api.UpdateProduct(operations.NewUpdateProductParams().WithID(productID).WithProduct(product)); err != nil {
		log.Fatal(err)
	}
}

// statusLogger records the status code of the last response.
type statusLogger struct {
	next http.RoundTripper
	last int
}

func (s *statusLogger) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := s.next.RoundTrip(req)
	if err == nil {
		s.last = resp.StatusCode
	}

	return resp, err
}
