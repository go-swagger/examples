// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package radar holds the radar images, sent as streams.
package radar

import "io"

// Image is the content of a radar image.
type Image io.Reader
