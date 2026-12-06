package assets

import "embed"

//go:embed cannon/*.png
var Cannon embed.FS

//go:embed music/*.mp3
var Music embed.FS

//go:embed ui/*.png
var UI embed.FS
