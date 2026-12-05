// Package schema embeds schema.sql so the binary can create its own tables.
package schema

import _ "embed"

//go:embed schema.sql
var SQL string
