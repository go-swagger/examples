// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package shop

import "github.com/go-openapi/strfmt"

// snippet:register

// RegisterFormats adds the formats "sku" and "price" to a registry.
//
// swagger build looks for this function, with this name and this signature.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(SKU), IsSKU)

	return registry.AddNumber("number", "price", new(Price), IsPrice)
}

// endsnippet:register
