// Package migrations embeds the versioned SQL files of the Notification database. Files are applied
// in name order, once each; an applied file is never edited (AGENTS.md section 5.8).
package migrations

import "embed"

// Files holds every *.sql migration.
//
//go:embed *.sql
var Files embed.FS
