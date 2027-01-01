// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package errors holds the fault codes of the stations. Its name clashes with github.com/go-openapi/errors, which
// every model imports: the generated code imports it as errorsext.
package errors

import (
	"context"
	"fmt"

	"github.com/go-openapi/strfmt"
)

// Code is a fault code, such as E042.
type Code string

// Validate rejects a code that does not start with E.
func (c Code) Validate(strfmt.Registry) error {
	if len(c) < 2 || c[0] != 'E' {
		return fmt.Errorf("fault code %q does not start with E", string(c))
	}

	return nil
}

// ContextValidate does the same as [Code.Validate].
func (c Code) ContextValidate(_ context.Context, formats strfmt.Registry) error {
	return c.Validate(formats)
}
