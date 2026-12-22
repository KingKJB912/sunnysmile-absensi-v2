// Package migrations menyimpan file SQL yang ikut di-embed ke binary.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
