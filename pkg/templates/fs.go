package templates

import "embed"

// FS embeds the static templates used by the generators.
//
//go:embed dockerfiles/*.tmpl helm/* helm/templates/* argocd/*.tmpl
var FS embed.FS

