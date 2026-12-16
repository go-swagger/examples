// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command gencerts writes the certificates of the server and of a carrier, signed by a new authority.
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/go-swagger/examples/prewired-auth/auth"
	"github.com/go-swagger/examples/prewired-auth/pki"
)

func main() {
	dir := flag.String("dir", "certs", "the directory of the certificates")
	flag.Parse()

	if err := pki.Write(*dir, auth.DemoCarrier()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("certificates written to %s\n", *dir)
}
