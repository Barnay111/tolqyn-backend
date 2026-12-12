// Package static embeds the public pages served next to the API (privacy policy, terms of
// use, account deletion) — the URLs given to the App Store and Google Play.
package static

import "embed"

//go:embed legal
var FS embed.FS
