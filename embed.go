package agentroom

import "embed"

// EmbeddedAssets bundles web/ and adapters/ into the standalone binary.
//
//go:embed all:web all:adapters
var EmbeddedAssets embed.FS
