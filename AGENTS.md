# Working on Punos

Keep window setup in `main.go`. The Ebitengine loop lives in `internal/game`. Handle input and advance animation in `Update`, render in `Draw`, and use the logical dimensions from `Layout` for both drawing and hit testing.

Keep bundled art under `assets` and embed it from that package so the game runs from any working directory.

Format changed Go files with `gofmt`. Run `go test ./...` and `go build .`. For visual or input changes, launch with `go run .` and check the affected controls.
