package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"bouncing-squares/internal/game"
)

func main() {
	g := game.New(640, 480)

	ebiten.SetWindowSize(int(g.WorldDims.X), int(g.WorldDims.Y))
	ebiten.SetWindowTitle("Hello, World!")

	g.Init(30000)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
