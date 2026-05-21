package migrations

import "embed"

// FS contains embedded spur-engage SQL migrations.
//
//go:embed *.up.sql
var FS embed.FS
