package generator

import (
	"math/rand"
)

// generates a grid filled by 10-15 percent of bombs, but at least two will be present
func GenerateGrid(n int, m int) [][]byte {
	if n < 3 || m < 3 {
		return [][]byte{}
	}

	grid := make([][]byte, n)
	for y := 0; y < n; y++ {
		grid[y] = make([]byte, m)
		for x := 0; x < m; x++ {
			grid[y][x] = '.'
		}
	}

	rBombsPercentage := (10 + (rand.Intn(5)))

	bombs := (n * m) * rBombsPercentage / 100

	if bombs < 2 {
		bombs = 2
	}

	if bombs >= (n * m) {
		bombs = (n * m) - 1
	}

	placed := 0
	for placed < bombs {
		rY := rand.Intn(n)
		rX := rand.Intn(m)

		if grid[rY][rX] == '*' {
			continue
		}

		grid[rY][rX] = '*'
		placed++
	}

	return grid
}

func Regenerate(matrix [][]byte, x, y int) (bool, [][]byte) {
	if matrix[x][y] == '*' {
		for i := 0; i < len(matrix); i++ {
			for j := 0; j < len(matrix[0]); j++ {
				if matrix[i][j] != '*' {
					matrix[i][j] = '*'
					matrix[x][y] = '.'
					return true, matrix
				}
			}
		}
	}
	return false, matrix
}

// does the same as the function above, but does not create a bomb on y, x
// y, x are player's first move
func GenerateSafeGrid(n, m int, y, x int) [][]byte {
	if n < 3 || m < 3 {
		return [][]byte{}
	}

	grid := make([][]byte, n)
	for y := 0; y < n; y++ {
		grid[y] = make([]byte, m)
		for x := 0; x < m; x++ {
			grid[y][x] = '.'
		}
	}

	rBombsPercentage := (10 + (rand.Intn(5)))

	bombs := (n * m) * rBombsPercentage / 100

	if bombs < 2 {
		bombs = 2
	}

	if bombs >= (n * m) {
		bombs = (n * m) - 1
	}

	placed := 0
	for placed < bombs {
		rY := rand.Intn(n)
		rX := rand.Intn(m)

		if grid[rY][rX] == '*' || (rY == y && rX == x) {
			continue
		}

		grid[rY][rX] = '*'
		placed++
	}
	return grid
}
