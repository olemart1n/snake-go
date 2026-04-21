package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func (d *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Snake")

	game := &Game{
		tick:        0,
		speed:       10,
		snake:       []Point{{x: 5, y: 5}},
		dirX:        1,
		dirY:        0,
		cellSize:    20,
		apple:       Point{x: 8, y: 8},
		inDigestion: []Point{},
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
