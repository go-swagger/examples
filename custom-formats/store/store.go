// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package store keeps the articles of the shop in memory.
package store

import (
	"maps"
	"slices"
	"sync"

	"github.com/go-swagger/examples/custom-formats/models"
	"github.com/go-swagger/examples/custom-formats/shop"
)

// Store holds articles by SKU. It is safe for concurrent use.
type Store struct {
	mu       sync.RWMutex
	articles map[shop.SKU]*models.Article
}

// New returns an empty store.
func New() *Store {
	return &Store{articles: make(map[shop.SKU]*models.Article)}
}

// Put adds an article, or replaces the one with the same SKU.
func (s *Store) Put(article *models.Article) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.articles[*article.Sku] = article
}

// Get returns the article with this SKU, if there is one.
func (s *Store) Get(sku shop.SKU) (*models.Article, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	article, ok := s.articles[sku]

	return article, ok
}

// UpTo returns the articles that cost limit or less, by SKU.
func (s *Store) UpTo(limit shop.Price) []*models.Article {
	s.mu.RLock()
	defer s.mu.RUnlock()

	found := make([]*models.Article, 0, len(s.articles))
	for _, sku := range slices.Sorted(maps.Keys(s.articles)) {
		if article := s.articles[sku]; article.Price.Cmp(limit) <= 0 {
			found = append(found, article)
		}
	}

	return found
}
