// Package migrations embeds the versioned SQL files of the Ticketing database. Files are applied in
// name order, once each (AGENTS.md section 5.8).
package migrations

import "embed"

// Files holds every *.sql migration.
//
//go:embed *.sql
var Files embed.FS
