package assets

import "embed"

//go:embed cats/*.jpg
var Cats embed.FS
