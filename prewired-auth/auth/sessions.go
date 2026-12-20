// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"crypto/rand"
	"net/http"
	"sync"
	"time"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/examples/prewired-auth/models"
)

// SessionCookie is the name of the session cookie, as in the x-go-cookie extension of the spec.
const SessionCookie = "sid"

const sessionLifetime = 5 * time.Minute

// Sessions keeps the sessions of the customers in memory.
type Sessions struct {
	mu       sync.Mutex
	sessions map[string]session
}

type session struct {
	principal *models.Principal
	expiry    time.Time
}

// NewSessions returns an empty set of sessions.
func NewSessions() *Sessions {
	return &Sessions{sessions: make(map[string]session)}
}

// snippet:session

// Open starts a session, and returns its cookie.
//
// A script cannot read the cookie (HttpOnly). A browser sends it over HTTPS only (Secure), and not with the requests that
// come from other sites (SameSite).
func (s *Sessions) Open(principal *models.Principal) *http.Cookie {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, opened := range s.sessions {
		if now.After(opened.expiry) {
			delete(s.sessions, id)
		}
	}

	id := rand.Text()
	s.sessions[id] = session{principal: principal, expiry: now.Add(sessionLifetime)}

	return &http.Cookie{
		Name:     SessionCookie,
		Value:    id,
		Path:     "/",
		MaxAge:   int(sessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}

// Check returns the customer of a session. It gets the value of the cookie.
func (s *Sessions) Check(_ context.Context, id string) (*models.Principal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	opened, ok := s.sessions[id]
	if !ok || time.Now().After(opened.expiry) {
		return nil, errors.Unauthenticated("session")
	}

	return opened.principal, nil
}

// endsnippet:session
