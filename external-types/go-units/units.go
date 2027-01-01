// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package units holds the measures of the stations. The generator does not read this package: it names the import
// after the directory, go-units, which is not a Go name, and writes go_units.
package units

import (
	"context"
	"errors"

	"github.com/go-openapi/strfmt"
)

// Celsius is a temperature.
type Celsius float64

// Validate rejects a temperature below absolute zero.
func (c Celsius) Validate(strfmt.Registry) error {
	if c < -273.15 {
		return errors.New("temperature is below absolute zero")
	}

	return nil
}

// ContextValidate does the same as [Celsius.Validate].
func (c Celsius) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return c.Validate(formats)
}

// Level is a battery level, from 0 to 100. The spec gives it hints.kind: primitive.
type Level int

// Validate rejects a level out of 0..100.
func (l Level) Validate(strfmt.Registry) error {
	if l < 0 || l > 100 {
		return errors.New("level is out of 0..100")
	}

	return nil
}

// ContextValidate does the same as [Level.Validate].
func (l Level) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return l.Validate(formats)
}
