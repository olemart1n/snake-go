package main

type Game struct {
	tick  int
	speed int

	dirX int
	dirY int

	snake    []Point
	cellSize int

	apple Point

	gameOver bool

	inDigestion []Point
}
type Point struct {
	x int
	y int
}
