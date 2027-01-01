// Package curriculum embeds the versioned curriculum seed (*.yaml).
// Each file describes one knowledge area; see README.md for the schema.
package curriculum

import "embed"

//go:embed *.yaml i18n
var Files embed.FS

// Glossary is the term dictionary (glossary/*.yaml, internal/glossary).
//
//go:embed glossary
var Glossary embed.FS

// Tasks are the practical tasks of the built-in courses (tasks/<locale>.yaml).
//
//go:embed tasks
var Tasks embed.FS
