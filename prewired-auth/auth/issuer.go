// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/examples/prewired-auth/models"
)

const (
	tokenLifetime = time.Minute
	maxBody       = 1 << 16
)

// Issuer is a small OAuth2 authorization server, with the client credentials grant only (RFC 6749 §4.4).
//
// It stands in for a real one, so that the example runs on its own. Do not use it in your application.
type Issuer struct {
	mu     sync.Mutex
	tokens map[string]grant
}

type grant struct {
	principal *models.Principal
	scopes    []string
	expiry    time.Time
}

// tokenResponse has a token, or an error (RFC 6749 §5).
type tokenResponse struct {
	AccessToken string `json:"access_token,omitempty"`
	TokenType   string `json:"token_type,omitempty"`
	ExpiresIn   int    `json:"expires_in,omitempty"`
	Scope       string `json:"scope,omitempty"`
	Error       string `json:"error,omitempty"`
}

// NewIssuer returns an authorization server that knows the application [DemoClientID].
func NewIssuer() *Issuer {
	return &Issuer{tokens: make(map[string]grant)}
}

// snippet:check-token

// CheckToken checks an access token. It returns its owner, and the scopes granted to it.
//
// The caller compares these scopes with those that the operation requires.
func (i *Issuer) CheckToken(_ context.Context, token string) (*models.Principal, []string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	granted, ok := i.tokens[token]
	if !ok || time.Now().After(granted.expiry) {
		return nil, nil, errors.Unauthenticated("bearer")
	}

	return granted.principal, granted.scopes, nil
}

// endsnippet:check-token

// ServeHTTP is the token endpoint.
func (i *Issuer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if r.Method != http.MethodPost || r.ParseForm() != nil || r.PostForm.Get("grant_type") != "client_credentials" {
		reply(w, http.StatusBadRequest, tokenResponse{Error: "unsupported_grant_type"})

		return
	}

	id, secret := clientCredentials(r)
	if id != DemoClientID || subtle.ConstantTimeCompare([]byte(secret), []byte(DemoClientSecret)) != 1 {
		w.Header().Set("WWW-Authenticate", `Basic realm="token"`)
		reply(w, http.StatusUnauthorized, tokenResponse{Error: "invalid_client"})

		return
	}

	scopes := strings.Fields(r.PostForm.Get("scope"))
	if len(scopes) == 0 {
		scopes = []string{ScopeRead} // the default of this application: it must ask for the right to write
	}
	for _, scope := range scopes {
		if !slices.Contains([]string{ScopeRead, ScopeWrite}, scope) {
			reply(w, http.StatusBadRequest, tokenResponse{Error: "invalid_scope"})

			return
		}
	}

	reply(w, http.StatusOK, tokenResponse{
		AccessToken: i.issue(scopes),
		TokenType:   "Bearer",
		ExpiresIn:   int(tokenLifetime.Seconds()),
		Scope:       strings.Join(scopes, " "),
	})
}

func (i *Issuer) issue(scopes []string) string {
	i.mu.Lock()
	defer i.mu.Unlock()

	now := time.Now()
	for token, granted := range i.tokens {
		if now.After(granted.expiry) {
			delete(i.tokens, token)
		}
	}

	token := rand.Text()
	i.tokens[token] = grant{principal: partner("acme"), scopes: scopes, expiry: now.Add(tokenLifetime)}

	return token
}

// clientCredentials reads the ID and the secret of the application from the Authorization header, or from the form.
func clientCredentials(r *http.Request) (id, secret string) {
	user, password, ok := r.BasicAuth()
	if !ok {
		return r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}

	// in the header, they are form-encoded first (RFC 6749 §2.3.1)
	id, errID := url.QueryUnescape(user)
	secret, errSecret := url.QueryUnescape(password)
	if errID != nil || errSecret != nil {
		return "", ""
	}

	return id, secret
}

func reply(w http.ResponseWriter, status int, body tokenResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil { //nolint:gosec // G117: the purpose of this endpoint is to return a token
		log.Printf("token endpoint: %v", err)
	}
}
