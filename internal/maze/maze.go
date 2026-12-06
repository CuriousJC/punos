package maze

import (
	"errors"
	"math/rand"
)

type Direction uint8

const (
	North Direction = iota
	East
	South
	West
)

type Point struct {
	X, Y int
}

type Maze struct {
	width, height int
	player, exit  Point
	openings      []uint8
}

var (
	ErrInvalidDimensions = errors.New("maze dimensions must be positive")
	ErrNilRandomSource   = errors.New("maze random source must not be nil")
)

func Generate(width, height int, rng *rand.Rand) (*Maze, error) {
	if width <= 0 || height <= 0 {
		return nil, ErrInvalidDimensions
	}
	if rng == nil {
		return nil, ErrNilRandomSource
	}

	maze := &Maze{
		width:    width,
		height:   height,
		player:   Point{},
		exit:     Point{X: width - 1, Y: height - 1},
		openings: make([]uint8, width*height),
	}
	visited := make([]bool, width*height)
	stack := []Point{{}}
	visited[0] = true

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		choices := make([]Direction, 0, 4)
		for direction := North; direction <= West; direction++ {
			next := neighbor(current, direction)
			if maze.inBounds(next) && !visited[maze.index(next)] {
				choices = append(choices, direction)
			}
		}
		if len(choices) == 0 {
			stack = stack[:len(stack)-1]
			continue
		}

		direction := choices[rng.Intn(len(choices))]
		next := neighbor(current, direction)
		maze.openings[maze.index(current)] |= bit(direction)
		maze.openings[maze.index(next)] |= bit(opposite(direction))
		visited[maze.index(next)] = true
		stack = append(stack, next)
	}
	return maze, nil
}

func (m *Maze) Width() int    { return m.width }
func (m *Maze) Height() int   { return m.height }
func (m *Maze) Player() Point { return m.player }
func (m *Maze) Exit() Point   { return m.exit }
func (m *Maze) Won() bool {
	return m.width > 0 && m.height > 0 && m.player == m.exit
}

func (m *Maze) HasPassage(x, y int, direction Direction) bool {
	point := Point{X: x, Y: y}
	if !m.inBounds(point) || direction > West {
		return false
	}
	return m.openings[m.index(point)]&bit(direction) != 0
}

func (m *Maze) Move(direction Direction) bool {
	if !m.HasPassage(m.player.X, m.player.Y, direction) {
		return false
	}
	m.player = neighbor(m.player, direction)
	return true
}

func (m *Maze) inBounds(point Point) bool {
	return point.X >= 0 && point.X < m.width && point.Y >= 0 && point.Y < m.height
}

func (m *Maze) index(point Point) int {
	return point.Y*m.width + point.X
}

func bit(direction Direction) uint8 {
	return 1 << direction
}

func opposite(direction Direction) Direction {
	return (direction + 2) % 4
}

func neighbor(point Point, direction Direction) Point {
	switch direction {
	case North:
		point.Y--
	case East:
		point.X++
	case South:
		point.Y++
	case West:
		point.X--
	}
	return point
}
