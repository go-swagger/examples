// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package pki creates the certificates of the example.
//
// It stands in for your certificate authority, so that the example runs on its own. Do not use it in your application.
package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

// Names of the files written by [Write].
const (
	CACert      = "ca.crt"
	ServerCert  = "server.crt"
	ServerKey   = "server.key"
	CarrierCert = "carrier.crt"
	CarrierKey  = "carrier.key"
)

const (
	lifetime = 30 * 24 * time.Hour

	dirMode  = 0o700
	certMode = 0o644
	keyMode  = 0o600
)

type keyPair struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// Write creates an authority, a certificate for a server on localhost, and one for a carrier with the given subject.
//
// It writes them to dir, with their private keys. It does not keep the key of the authority: each call to Write creates
// another authority.
func Write(dir string, carrier pkix.Name) error {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}

	authority, err := sign(&x509.Certificate{
		Subject:               pkix.Name{CommonName: "Parcels demo authority"},
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}, nil)
	if err != nil {
		return err
	}

	server, err := sign(&x509.Certificate{
		Subject:     pkix.Name{CommonName: "localhost"},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:    []string{"localhost"},
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
	}, authority)
	if err != nil {
		return err
	}

	client, err := sign(&x509.Certificate{
		Subject:     carrier,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, authority)
	if err != nil {
		return err
	}

	if err := writeCert(dir, CACert, authority); err != nil {
		return err
	}
	if err := writePair(dir, ServerCert, ServerKey, server); err != nil {
		return err
	}

	return writePair(dir, CarrierCert, CarrierKey, client)
}

// sign creates a certificate signed by the authority, or a self-signed one when authority is nil.
func sign(template *x509.Certificate, authority *keyPair) (*keyPair, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	if authority == nil {
		authority = &keyPair{cert: template, key: key}
	}

	now := time.Now()
	template.NotBefore = now.Add(-time.Minute)
	template.NotAfter = now.Add(lifetime)

	der, err := x509.CreateCertificate(rand.Reader, template, authority.cert, &key.PublicKey, authority.key)
	if err != nil {
		return nil, fmt.Errorf("certificate of %q: %w", template.Subject, err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("certificate of %q: %w", template.Subject, err)
	}

	return &keyPair{cert: cert, key: key}, nil
}

func writePair(dir, certFile, keyFile string, pair *keyPair) error {
	if err := writeCert(dir, certFile, pair); err != nil {
		return err
	}

	der, err := x509.MarshalPKCS8PrivateKey(pair.key)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, keyFile), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), keyMode)
}

func writeCert(dir, file string, pair *keyPair) error {
	block := &pem.Block{Type: "CERTIFICATE", Bytes: pair.cert.Raw}

	return os.WriteFile(filepath.Join(dir, file), pem.EncodeToMemory(block), certMode) //nolint:gosec // the cert can be readable
}
