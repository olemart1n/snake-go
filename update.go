package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func (g *Game) Update() error {
	if g.gameOver {
		// RESTART
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			g.Reset()
		}
	}
	g.tick++
	if g.tick%g.speed != 0 {
		return nil
	}

	if ebiten.IsKeyPressed(ebiten.KeyRight) && g.dirX != -1 {
		g.dirX = 1
		g.dirY = 0
	}
	if ebiten.IsKeyPressed(ebiten.KeyLeft) && g.dirX != 1 {
		g.dirX = -1
		g.dirY = 0
	}
	if ebiten.IsKeyPressed(ebiten.KeyUp) && g.dirY != 1 {
		g.dirX = 0
		g.dirY = -1
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) && g.dirY != -1 {
		g.dirX = 0
		g.dirY = 1
	}
	// nytt hode
	head := g.snake[0]
	newHead := Point{
		x: head.x + g.dirX,
		y: head.y + g.dirY,
	}

	// 🛑 VEGG KOLLISJON
	gridW := 640 / g.cellSize
	gridH := 480 / g.cellSize

	if newHead.x < 0 || newHead.y < 0 || newHead.x >= gridW || newHead.y >= gridH {
		g.gameOver = true
		return nil
	}

	// 🛑 KOLLISJON MED SEG SELV

	for _, segment := range g.snake {
		if segment.x == newHead.x && segment.y == newHead.y {
			g.gameOver = true
			return nil
		}
	}
	// legg til hode
	g.snake = append([]Point{newHead}, g.snake...)

	if newHead.x == g.apple.x && newHead.y == g.apple.y {
		g.apple = g.SpawnApple()
	} else {
		// fjern hale
		g.snake = g.snake[:len(g.snake)-1]
	}
	return nil
}
