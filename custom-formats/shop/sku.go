// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package shop

import (
	"fmt"
	"regexp"

	"github.com/go-openapi/strfmt"
)

var skuPattern = regexp.MustCompile(`^[A-Z]{3}-[0-9]{4}$`)

// snippet:sku

var _ strfmt.Format = new(SKU)

// SKU identifies an article: three letters for the department, then four digits, such as TEA-0042.
type SKU string

// IsSKU tells if text is a valid SKU.
func IsSKU(text string) bool { return skuPattern.MatchString(text) }

// String returns the SKU.
func (s SKU) String() string { return string(s) }

// MarshalText returns the text of a JSON string.
func (s SKU) MarshalText() ([]byte, error) { return []byte(s), nil }

// UnmarshalText reads a JSON string, or a parameter. It returns an error if the text is not a SKU.
func (s *SKU) UnmarshalText(text []byte) error {
	if !IsSKU(string(text)) {
		return fmt.Errorf("a SKU looks like TEA-0042, but got %q", text)
	}
	*s = SKU(text)

	return nil
}

// endsnippet:sku
