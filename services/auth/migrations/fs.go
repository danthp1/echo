// Package migrations embeds the SQL migration files for use at runtime.
// Other packages (internal/migrate) import this to obtain the embedded FS.
package migrations

import "embed"

// FS holds the embedded *.sql migration files.
// The path is valid because this file is in the same directory as the .sql files.
//
//go:embed *.sql
var FS embed.FS
