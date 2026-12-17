// Package web holds the embedded UI.
package web

import "embed"

// Files contains the UI served by the app. web/test is left out on purpose.
//
//go:embed index.html css js fonts
var Files embed.FS
