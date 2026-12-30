// Package schemas embeds the content JSON Schemas so that every tool validates against the same files.
package schemas

import "embed"

// FS holds every *.schema.json file in this directory.
//
//go:embed *.schema.json
var FS embed.FS
