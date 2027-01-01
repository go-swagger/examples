// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package store keeps the assets and the yards of the fleet in memory.
package store

import (
	"errors"
	"sync"

	"github.com/go-swagger/examples/polymorphism/models"
)

// ErrExists is returned by [Store.AddAsset] when an asset with the same id is stored.
var ErrExists = errors.New("an asset with this id exists")

// Store holds assets of any kind, and yards.
type Store struct {
	mu     sync.Mutex
	assets []models.Asset
	yards  map[string]*models.Yard
}

// New returns an empty store.
func New() *Store {
	return &Store{yards: make(map[string]*models.Yard)}
}

// AddAsset stores an asset. It returns [ErrExists] if its id is taken.
func (s *Store) AddAsset(asset models.Asset) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, stored := range s.assets {
		if *stored.ID() == *asset.ID() {
			return ErrExists
		}
	}
	s.assets = append(s.assets, asset)

	return nil
}

// Asset returns the asset with this id, or false.
func (s *Store) Asset(id string) (models.Asset, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, stored := range s.assets {
		if *stored.ID() == id {
			return stored, true
		}
	}

	return nil, false
}

// Assets returns every asset, in the order they were added.
func (s *Store) Assets() models.Fleet {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append(models.Fleet{}, s.assets...)
}

// snippet:sensors

// Sensors returns the assets that are sensors, whatever their kind of sensor.
func (s *Store) Sensors() []models.Sensor {
	s.mu.Lock()
	defer s.mu.Unlock()

	sensors := []models.Sensor{}
	for _, stored := range s.assets {
		if sensor, ok := stored.(models.Sensor); ok {
			sensors = append(sensors, sensor)
		}
	}

	return sensors
}

// endsnippet:sensors

// PutYard creates or replaces a yard.
func (s *Store) PutYard(yard *models.Yard) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.yards[*yard.Name] = yard
}

// Yard returns the yard with this name, or false.
func (s *Store) Yard(name string) (*models.Yard, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	yard, ok := s.yards[name]

	return yard, ok
}
