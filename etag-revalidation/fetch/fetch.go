// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package fetch gets products with the generated client, and keeps a copy of each with its ETag.
//
// Each method uses another way to revalidate the copy:
//
//   - [Fetcher.Declared] sends If-None-Match as a parameter declared in the spec;
//   - [Fetcher.WithOption] uses [client.WithRevalidation], which needs no declaration in the spec;
//   - [Fetcher.Legacy] uses [client.WithRevalidation] with a server that ignores If-None-Match.
package fetch

import (
	"errors"
	"sync"

	"github.com/go-openapi/runtime/client"

	"github.com/go-swagger/examples/etag-revalidation/client/operations"
	"github.com/go-swagger/examples/etag-revalidation/models"
)

// Result is a product, and whether it came from the copy.
type Result struct {
	Product   models.Product
	FromCache bool
}

// snippet:cache
// entry holds a copy of a product and the validators of its response.
type entry struct {
	product models.Product
	rv      client.Revalidators
}

// Fetcher gets products, and keeps a copy of each. It is safe for concurrent use.
type Fetcher struct {
	api operations.ClientService

	mu sync.Mutex
	// copies is keyed by operation and product: include everything that changes the response,
	// such as parameters, Accept or the identity of the user.
	copies map[string]entry
}

// endsnippet:cache

// New returns a [Fetcher] with no copy.
func New(api operations.ClientService) *Fetcher {
	return &Fetcher{api: api, copies: make(map[string]entry)}
}

// snippet:declared

// Declared sends the ETag of its copy in the If-None-Match parameter declared in the spec.
// The generated client returns the declared 304 as a *GetProductNotModified error.
func (f *Fetcher) Declared(id string) (Result, error) {
	key := "getProduct/" + id
	cached, known := f.get(key)

	params := operations.NewGetProductParams().WithID(id)
	if known {
		params.SetIfNoneMatch(&cached.rv.ETag)
	}

	ok, err := f.api.GetProduct(params)
	if _, notModified := errors.AsType[*operations.GetProductNotModified](err); notModified {
		return Result{Product: cached.product, FromCache: true}, nil
	}
	if err != nil {
		return Result{}, err
	}

	f.put(key, entry{product: *ok.Payload, rv: client.Revalidators{ETag: ok.ETag}})

	return Result{Product: *ok.Payload}, nil
}

// endsnippet:declared

// snippet:withOption

// WithOption passes [client.WithRevalidation] to the generated client.
// The option sends If-None-Match, and returns [client.ErrNotModified] on a 304.
func (f *Fetcher) WithOption(id string) (Result, error) {
	key := "getProduct/" + id
	cached, _ := f.get(key)
	rv := cached.rv // a copy: the option writes to it

	ok, err := f.api.GetProduct(operations.NewGetProductParams().WithID(id), client.WithRevalidation(&rv))
	if errors.Is(err, client.ErrNotModified) {
		return Result{Product: cached.product, FromCache: true}, nil
	}
	if err != nil {
		return Result{}, err
	}

	f.put(key, entry{product: *ok.Payload, rv: rv})

	return Result{Product: *ok.Payload}, nil
}

// endsnippet:withOption

// snippet:legacy

// Legacy uses [client.WithRevalidation] with a server that ignores If-None-Match and always sends the body.
// The option compares the ETag of the 200 with the one it sent, and does not decode the body when they match.
func (f *Fetcher) Legacy(id string) (Result, error) {
	key := "getLegacyProduct/" + id
	cached, _ := f.get(key)
	rv := cached.rv

	ok, err := f.api.GetLegacyProduct(operations.NewGetLegacyProductParams().WithID(id), client.WithRevalidation(&rv))
	if errors.Is(err, client.ErrNotModified) {
		return Result{Product: cached.product, FromCache: true}, nil
	}
	if err != nil {
		return Result{}, err
	}

	f.put(key, entry{product: *ok.Payload, rv: rv})

	return Result{Product: *ok.Payload}, nil
}

// endsnippet:legacy

func (f *Fetcher) get(key string) (entry, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	e, ok := f.copies[key]

	return e, ok
}

func (f *Fetcher) put(key string, e entry) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.copies[key] = e
}
