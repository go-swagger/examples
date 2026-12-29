// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package shop

import (
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestParsePrice(t *testing.T) {
	for text, want := range map[string]string{"12.5": "12.50", "0": "0.00", "-0.05": "-0.05", "100": "100.00"} {
		price, err := ParsePrice(text)
		require.NoError(t, err, text)
		assert.Equal(t, want, price.String())
	}

	for _, text := range []string{"", "1.234", "1e2", `"1.23"`, ".5", "1234567890123456"} {
		assert.False(t, IsPrice(text), text)
	}
}

func TestRegisterFormats(t *testing.T) {
	registry, ok := strfmt.NewFormats().(strfmt.ExtendedRegistry)
	require.True(t, ok)
	require.NoError(t, RegisterFormats(registry))

	assert.True(t, registry.Validates("sku", "TEA-0042"))
	assert.False(t, registry.Validates("sku", "TEA-42"))
	assert.True(t, registry.Validates("price", "12.50"))
	assert.False(t, registry.Validates("price", "12.505"))
}
