package migrations

import "embed"

// Files contains the versioned Core SQLite migrations.
//
//go:embed *.sql
var Files embed.FS
