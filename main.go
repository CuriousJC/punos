package main

import (
	"log"

	"github.com/curiousjc/punos/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	g, err := game.New()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("Cannon")
	ebiten.SetWindowSize(game.Width, game.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
