// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package models

// This file is hand-written. The spec refers to these types with an x-go-type that has no import: they belong to the
// models package, next to the generated models.

import (
	"context"
	"errors"
	"io"

	"github.com/go-openapi/strfmt"
)

// StationCode identifies a station, such as LYS-01.
type StationCode string

// Validate rejects an empty code.
func (c StationCode) Validate(strfmt.Registry) error {
	if c == "" {
		return errors.New("station code is empty")
	}

	return nil
}

// ContextValidate does the same as [StationCode.Validate].
func (c StationCode) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return c.Validate(formats)
}

// Floor is the floor of the building where a station is installed.
type Floor int

// Validate accepts any floor.
func (Floor) Validate(strfmt.Registry) error { return nil }

// ContextValidate accepts any floor.
func (Floor) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// SensorSpec describes a sensor of a station.
type SensorSpec struct {
	Model string `json:"model"`
}

// Validate rejects a sensor without a model.
func (s SensorSpec) Validate(strfmt.Registry) error {
	if s.Model == "" {
		return errors.New("sensor has no model")
	}

	return nil
}

// ContextValidate does the same as [SensorSpec.Validate].
func (s SensorSpec) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return s.Validate(formats)
}

// Snapshot is the content of a camera snapshot.
type Snapshot io.Reader
