package main

import "math/rand/v2"

func (g *Game) SpawnApple() Point {
	gridWidth := 640 / g.cellSize
	gridHeight := 480 / g.cellSize

	for {
		p := Point{
			x: rand.IntN(gridWidth),
			y: rand.IntN(gridHeight),
		}

		collides := false

		for _, s := range g.snake {
			if s.x == p.y && s.y == p.y {
				collides = true
				break
			}
		}

		if !collides {
			return p
		}
	}
}
