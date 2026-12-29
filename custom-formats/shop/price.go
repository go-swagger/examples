// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package shop

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"

	"github.com/go-openapi/strfmt"
)

// The number of digits keeps the cents in an int64.
var pricePattern = regexp.MustCompile(`^(-?)([0-9]{1,15})(?:\.([0-9]{1,2}))?$`)

// snippet:price

var _ strfmt.NumberFormat = new(Price)

// Price is an exact amount, in cents. A float64 can't hold 0.10.
type Price struct{ cents int64 }

// ParsePrice reads a number with 2 decimals at most.
func ParsePrice(text string) (Price, error) {
	parts := pricePattern.FindStringSubmatch(text)
	if parts == nil {
		return Price{}, fmt.Errorf("a price has 2 decimals at most, but got %q", text)
	}

	sign, units, decimals := parts[1], parts[2], (parts[3] + "00")[:2]
	cents, err := strconv.ParseInt(sign+units+decimals, 10, 64)

	return Price{cents: cents}, err
}

// IsPrice tells if text is a valid price.
func IsPrice(text string) bool {
	_, err := ParsePrice(text)

	return err == nil
}

// Cmp compares two prices. The generated code calls it to check minimum and maximum.
func (p Price) Cmp(other Price) int { return cmp.Compare(p.cents, other.cents) }

// String returns the price with 2 decimals.
func (p Price) String() string {
	sign, cents := "", p.cents
	if cents < 0 {
		sign, cents = "-", -cents
	}

	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// MarshalJSON returns a JSON number, without quotes.
func (p Price) MarshalJSON() ([]byte, error) { return []byte(p.String()), nil }

// UnmarshalJSON reads a JSON number.
func (p *Price) UnmarshalJSON(data []byte) error {
	price, err := ParsePrice(string(data))
	if err != nil {
		return err
	}
	*p = price

	return nil
}

// endsnippet:price
