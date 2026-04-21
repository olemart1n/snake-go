package main

func (g *Game) Reset() {
	g.snake = []Point{{x: 5, y: 5}}
	g.dirX = 1
	g.dirY = 0
	g.apple = g.SpawnApple()
	g.gameOver = false
	g.tick = 0
}
