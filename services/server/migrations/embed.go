// Package migrations menanamkan file migrasi goose ke binary API.
package migrations

import "embed"

// FS berisi file SQL migrasi di folder ini.
//
//go:embed *.sql
var FS embed.FS
