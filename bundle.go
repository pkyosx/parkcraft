// Package bundle is only here because go:embed cannot reach the folders beside server/
// from inside it. The program itself is in server/.
package bundle

import "embed"

//go:embed admin
var Admin embed.FS

//go:embed avatars
var Avatars embed.FS

//go:embed docs/AGENTS.md docs/visit.md docs/games/*.md
var Guide embed.FS

//go:embed examples/avatars
var DemoAvatars embed.FS

//go:embed places
var Places embed.FS

//go:embed receiver/dist receiver/README.md receiver/build.sh receiver/main.go receiver/parents_unix.go receiver/parents_windows.go
var Receiver embed.FS

//go:embed specs/*.json
var Specs embed.FS

//go:embed specs/starters/*.star
var Starters embed.FS

//go:embed web
var Web embed.FS

//go:embed web/world.html web/world.js web/world.js.LEGAL.txt web/world.css web/photo.html web/art/*.svg web/art/*.webp web/art/cells.json web/art/*/*.svg web/art/staff/*.png web/art/xmas
var World embed.FS
