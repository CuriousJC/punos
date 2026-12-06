package maze

import (
	"math/rand"
	"testing"
)

func TestGenerateCreatesDeterministicConnectedMaze(t *testing.T) {
	const width, height = 17, 11
	first, err := Generate(width, height, rand.New(rand.NewSource(23)))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Generate(width, height, rand.New(rand.NewSource(23)))
	if err != nil {
		t.Fatal(err)
	}

	start := first.Player()
	visited := map[Point]bool{start: true}
	queue := []Point{start}
	edges := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			for direction := North; direction <= West; direction++ {
				if first.HasPassage(x, y, direction) != second.HasPassage(x, y, direction) {
					t.Fatalf("same seed produced different passage at (%d,%d), direction %d", x, y, direction)
				}
				if !first.HasPassage(x, y, direction) {
					continue
				}
				next := neighbor(Point{X: x, Y: y}, direction)
				if !first.HasPassage(next.X, next.Y, opposite(direction)) {
					t.Fatalf("passage at (%d,%d) is not reciprocal", x, y)
				}
				if direction == East || direction == South {
					edges++
				}
			}
		}
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for direction := North; direction <= West; direction++ {
			if !first.HasPassage(current.X, current.Y, direction) {
				continue
			}
			next := neighbor(current, direction)
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	if len(visited) != width*height {
		t.Fatalf("visited %d of %d cells", len(visited), width*height)
	}
	if edges != width*height-1 {
		t.Fatalf("maze has %d passages; want %d", edges, width*height-1)
	}
}

func TestMoveRespectsWallsAndReachesExit(t *testing.T) {
	m, err := Generate(1, 2, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	if m.Move(West) || m.Player() != (Point{}) {
		t.Fatal("player moved through a wall")
	}
	if !m.Move(South) || m.Player() != m.Exit() || !m.Won() {
		t.Fatal("player could not reach the exit through the passage")
	}
}

func TestGenerateRejectsInvalidInputs(t *testing.T) {
	if _, err := Generate(0, 1, rand.New(rand.NewSource(1))); err != ErrInvalidDimensions {
		t.Fatalf("invalid dimensions error = %v", err)
	}
	if _, err := Generate(1, 1, nil); err != ErrNilRandomSource {
		t.Fatalf("nil source error = %v", err)
	}
}
