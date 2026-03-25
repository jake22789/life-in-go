package main
import "testing"


func TestStillLifeBlock(t *testing.T) {
    grid := makeGrid(4, 4)
    next := makeGrid(4, 4)

    // block pattern
    grid[1][1], grid[1][2] = 1, 1
    grid[2][1], grid[2][2] = 1, 1

    stepBoard(grid, next, false)

    // check ALL relevant cells
    if next[1][1] != 1 || next[1][2] != 1 ||
       next[2][1] != 1 || next[2][2] != 1 {
        t.Fatal("block should remain stable")
    }
}

func BenchmarkSequential(b *testing.B) {
    for i := 0; i < b.N; i++ {
        grid := makeGrid(40, 40)
        next := makeGrid(40, 40)

        stepBoard(grid, next, false)
    }
}

func BenchmarkParallel(b *testing.B) {
    for i := 0; i < b.N; i++ {
        grid := makeGrid(40, 40)
        next := makeGrid(40, 40)

        stepBoard(grid, next, true)
    }
}