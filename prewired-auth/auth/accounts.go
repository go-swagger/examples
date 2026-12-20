// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package auth has the accounts of the example, and checks their credentials.
package auth

import (
	"context"
	"crypto/x509/pkix"

	"golang.org/x/crypto/bcrypt"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/examples/prewired-auth/models"
)

// Credentials of the example, shared by the server and the demo client.
//
// In your application, read the secrets from the environment or from a vault, and keep only the hash of the passwords.
const (
	DemoUser     = "alice"
	DemoPassword = "alice-demo-password"

	DemoPartnerKey  = "acme-demo-key"
	DemoTrackingKey = "tracking-demo-key"

	DemoClientID     = "acme-app"
	DemoClientSecret = "acme-app-demo-secret" //nolint:gosec // G101: a demo credential, public on purpose
)

// demoPasswordHash is the bcrypt hash of [DemoPassword], made with [bcrypt.GenerateFromPassword].
//
// The server checks the password against this hash, and never reads [DemoPassword].
const demoPasswordHash = "$2a$10$M8354AffGHLTkFJ6EdqhruwROp1UYFlA2ZVwBj9b24mqfhvT7PLIq" //nolint:gosec // G101: the hash of a demo password, public on purpose

// Scopes of the partner applications, as in the spec.
const (
	ScopeRead  = "parcels:read"
	ScopeWrite = "parcels:write"
)

// PartnerKeys returns the API keys of the partners.
func PartnerKeys() map[string]*models.Principal {
	return map[string]*models.Principal{DemoPartnerKey: partner("acme")}
}

// TrackingKeys returns the API keys that show the recipient of a parcel.
func TrackingKeys() map[string]*models.Principal {
	return map[string]*models.Principal{
		DemoTrackingKey: {Name: "tracking page", Kind: models.PrincipalKindTracking},
	}
}

// DemoCarrier returns the subject of the carrier's certificate.
func DemoCarrier() pkix.Name {
	return pkix.Name{CommonName: "fastship", Organization: []string{"Parcels demo"}}
}

// Carriers returns the carriers, by the subject of their certificate.
//
// A subject is unique within one certificate authority only: the server of this example accepts one.
func Carriers() map[string]*models.Principal {
	return map[string]*models.Principal{
		DemoCarrier().String(): {Name: "fastship", Kind: models.PrincipalKindCarrier},
	}
}

// snippet:check-customer

// CheckCustomer checks the user and the password of a customer.
//
// It compares the password even if the user is unknown, so that the response time does not tell which users exist.
func CheckCustomer(_ context.Context, user, password string) (*models.Principal, error) {
	err := bcrypt.CompareHashAndPassword([]byte(demoPasswordHash), []byte(password))
	if err != nil || user != DemoUser {
		return nil, errors.Unauthenticated("basic")
	}

	return &models.Principal{Name: user, Kind: models.PrincipalKindCustomer}, nil
}

// endsnippet:check-customer

func partner(name string) *models.Principal {
	return &models.Principal{Name: name, Kind: models.PrincipalKindPartner}
}
