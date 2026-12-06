# Working on Punos

Before using Git or GitHub, read the shared [GitHub workflow](.claude/skills/github-workflow/SKILL.md). Leave changes unstaged for the owner's review unless asked to stage or commit.

Keep window setup in `main.go`. The Ebitengine loop lives in `internal/game`. Handle input and advance animation in `Update`, render in `Draw`, and use the logical dimensions from `Layout` for both drawing and hit testing.

Keep bundled art under `assets` and embed it from that package so the game runs from any working directory.

When implementing a gameplay mechanic, record its agreed rules in `MECHANICS.md`. Implement rule resolution in plain Go so tests can exercise a turn without opening a window. Let the Ebitengine loop translate input into actions and draw the resulting state.

Format changed Go files with `gofmt`. Run `go test ./...` and `go build .`. For visual or input changes, launch with `go run .` and check the affected controls.
