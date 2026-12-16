// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package store keeps the parcels in memory.
package store

import (
	"fmt"
	"sync"

	"github.com/go-swagger/examples/prewired-auth/models"
)

// Store keeps the parcels in memory. Its methods return copies.
type Store struct {
	mu      sync.Mutex
	parcels []models.Parcel
}

// New returns a store with one parcel.
func New() *Store {
	return &Store{parcels: []models.Parcel{{
		ID: "p1", Recipient: new("Bob"), Location: "Lyon", Sender: "alice",
	}}}
}

// List returns all the parcels.
func (s *Store) List() []*models.Parcel {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]*models.Parcel, 0, len(s.parcels))
	for _, parcel := range s.parcels {
		list = append(list, &parcel)
	}

	return list
}

// Get returns a parcel, or nil.
func (s *Store) Get(id string) *models.Parcel {
	for _, parcel := range s.List() {
		if parcel.ID == id {
			return parcel
		}
	}

	return nil
}

// Move changes the location of a parcel. It returns the parcel, or nil if there is none with this id.
func (s *Store) Move(id, location string) *models.Parcel {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.parcels {
		if s.parcels[i].ID == id {
			s.parcels[i].Location = location
			moved := s.parcels[i]

			return &moved
		}
	}

	return nil
}

// Add registers a parcel of sender.
func (s *Store) Add(recipient, sender string) *models.Parcel {
	s.mu.Lock()
	defer s.mu.Unlock()

	parcel := models.Parcel{
		ID:        fmt.Sprintf("p%d", len(s.parcels)+1),
		Recipient: &recipient,
		Location:  "Paris",
		Sender:    sender,
	}
	s.parcels = append(s.parcels, parcel)

	return &parcel
}
