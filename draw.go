package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

func (g *Game) Draw(screen *ebiten.Image) {
	// tegningen skjer her
	screen.Fill(color.Black)

	if g.gameOver {
		ebitenutil.DebugPrint(screen, " GAME OVER - PRESS r TO RESTART")
	}
	for _, segment := range g.snake {
		x := float32(segment.x * g.cellSize)
		y := float32(segment.y * g.cellSize)

		vector.FillRect(screen, x, y, float32(g.cellSize), float32(g.cellSize), color.White, false)
	}
	// TEGN EPPLE
	vector.FillRect(screen, float32(g.apple.x)*float32(g.cellSize), float32(g.apple.y)*float32(g.cellSize), float32(g.cellSize), float32(g.cellSize), color.RGBA{255, 0, 0, 255}, false)
}
