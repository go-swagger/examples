// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package geo holds the location types of the stations. The spec refers to them with x-go-type.
package geo

import (
	"context"
	"errors"

	"github.com/go-openapi/strfmt"
)

// Altitude is a height above sea level, in meters.
type Altitude int

// Validate rejects an altitude below the Dead Sea.
func (a Altitude) Validate(strfmt.Registry) error {
	if a < -430 {
		return errors.New("altitude is below -430 m")
	}

	return nil
}

// ContextValidate does the same as [Altitude.Validate].
func (a Altitude) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return a.Validate(formats)
}

// Zone is the name of a climate zone.
type Zone string

// Validate rejects an empty zone.
func (z Zone) Validate(strfmt.Registry) error {
	if z == "" {
		return errors.New("zone is empty")
	}

	return nil
}

// ContextValidate does the same as [Zone.Validate].
func (z Zone) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return z.Validate(formats)
}

// Point is a position in degrees.
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Validate rejects a position outside the ranges of latitude and longitude.
func (p Point) Validate(strfmt.Registry) error {
	if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
		return errors.New("point is out of range")
	}

	return nil
}

// ContextValidate does the same as [Point.Validate].
func (p Point) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return p.Validate(formats)
}

// Path is a line made of points. The spec gives it hints.kind: array.
type Path []Point

// Validate checks each point.
func (p Path) Validate(formats strfmt.Registry) error {
	for _, point := range p {
		if err := point.Validate(formats); err != nil {
			return err
		}
	}

	return nil
}

// ContextValidate does the same as [Path.Validate].
func (p Path) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return p.Validate(formats)
}

// Labels are free tags. The spec gives them hints.kind: map.
type Labels map[string]string

// Validate accepts any labels.
func (Labels) Validate(strfmt.Registry) error { return nil }

// ContextValidate accepts any labels.
func (Labels) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// Shape is any GeoJSON geometry, decoded as a generic value. It has no Validate method.
type Shape any

// Region is an area that can check itself. The spec sets noValidation: false, so that the models call Validate.
type Region interface {
	Validate(formats strfmt.Registry) error
}
