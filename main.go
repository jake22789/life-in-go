package main

import ("sync")
import ("fmt")

//Avoid writing explicit loops by using the following code:
// given code
func ModWrap(index, length int) int {
	return (index%length + length) % length
}

func ForRange(start, end int, action func(int)) {
	for i := start; i < end; i++ {
		action(i)
	}
}

func Repeat(count int, action func()) {
	ForRange(0, count, func(_ int) {
		action()
	})
}

func ForRange2d(rowsStart, rowsEnd, columnsStart, columnsEnd int, action func(int, int)) {
	ForRange(rowsStart, rowsEnd, func(row int) {
		ForRange(columnsStart, columnsEnd, func(column int) {
			action(row, column)
		}) 
	})
}

func AddJob(group *sync.WaitGroup, job func()) {
	group.Add(1)
	go func() {
		defer group.Done()
		job()
	}()
}

func ForRangeParallel(group *sync.WaitGroup, start, end int, action func(int)) {
	ForRange(start, end, func(i int) {
		AddJob(group, func() {
			action(i)
		})
	})
}

func ForRange2dParallel(group *sync.WaitGroup, rowsStart, rowEnd, columnStart, columnEnd int, action func(int, int)) {
	ForRange2d(rowsStart, rowEnd, columnStart, columnEnd, func(row, column int) {
		AddJob(group, func() {
			action(row, column)
		})
	})
}
// my code 

func countNeighbors(grid [][]int, row, col int) int {
	rows := len(grid)
	cols := len(grid[0])
	count := 0

	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}

			r := ModWrap(row+dr, rows)
			c := ModWrap(col+dc, cols)

			count += grid[r][c]
		}
	}

	return count
}

func nextState(current, neighbors int) int {
	if current == 1 {
		if neighbors < 2 || neighbors > 3 {
			return 0
		}
		return 1
	}

	if neighbors == 3 {
		return 1
	}

	return 0
}

func makeGrid(rows, cols int) [][]int {
    grid := make([][]int, rows)
    for i := range grid {
        grid[i] = make([]int, cols)
    }
    return grid
}

func stepRegion(current, next [][]int, rowStart, rowEnd, colStart, colEnd int) {
    ForRange2d(rowStart, rowEnd, colStart, colEnd, func(r, c int) {
        neighbors := countNeighbors(current, r, c)
        next[r][c] = nextState(current[r][c], neighbors)
    })
}

func stepBoard(current, next [][]int, parallel bool) {
    rows := len(current)
    cols := len(current[0])

    if !parallel {
        stepRegion(current, next, 0, rows, 0, cols)
        return
    }

    var wg sync.WaitGroup

   ForRange(0, rows, func(r int) {
    AddJob(&wg, func() {
        stepRegion(current, next, r, r+1, 0, cols)
    })
})

    wg.Wait()
}


func run(current, next [][]int, steps int, parallel bool) [][]int {
    Repeat(steps, func() {
        stepBoard(current, next, parallel)
        current, next = next, current
    })
    return current
}

func printLiveCells(grid [][]int) {
    rows := len(grid)
    cols := len(grid[0])

    ForRange2d(0, rows, 0, cols, func(r, c int) {
        if grid[r][c] == 1 {
            fmt.Printf("(%d,%d) ", r, c)
        }
    })
    fmt.Println()
}

func main() {
    rows := 40
    cols := 40
    steps := 1000

    current := makeGrid(rows, cols)
    next := makeGrid(rows, cols)
	
    current[1][2] = 1
    current[2][3] = 1
    current[3][1] = 1
    current[3][2] = 1
    current[3][3] = 1

    printLiveCells(current)

    current = run(current, next, steps, false)

    printLiveCells(current)
}

