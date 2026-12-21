// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package store keeps the products of the catalog, with a version number for each.
package store

import (
	"fmt"
	"sync"

	"github.com/go-swagger/examples/etag-revalidation/models"
)

// DemoID is the ID of the product in a new store.
const DemoID = "p1"

// Store holds the products. It is safe for concurrent use.
type Store struct {
	mu       sync.Mutex
	products map[string]models.Product
	versions map[string]int
}

// New returns a store with one product, [DemoID].
func New() *Store {
	return &Store{
		products: map[string]models.Product{
			DemoID: {ID: DemoID, Name: new("Kettle"), Price: new(30.0)},
		},
		versions: map[string]int{DemoID: 1},
	}
}

// Get returns a product and its ETag, or false if the product does not exist.
func (s *Store) Get(id string) (models.Product, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.products[id]

	return p, etagOf(s.versions[id]), ok
}

// Update replaces a product, and returns it with its new ETag.
// It returns false if the product does not exist.
func (s *Store) Update(id string, p models.Product) (models.Product, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[id]; !ok {
		return models.Product{}, "", false
	}

	p.ID = id
	s.products[id] = p
	s.versions[id]++

	return p, etagOf(s.versions[id]), true
}

// etagOf builds the ETag of a version. The quotes are part of the ETag.
func etagOf(version int) string {
	return fmt.Sprintf(`"v%d"`, version)
}
