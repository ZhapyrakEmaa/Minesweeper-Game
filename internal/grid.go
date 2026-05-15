package internal

// returns bomb number of the grid
func GetBombNumber(matrix [][]byte) int {
	cnt := 0
	for _, row := range matrix {
		for _, c := range row {
			if c == '*' {
				cnt++
			}
		}
	}

	return cnt
}

func IsBomb(c byte) bool {
	return c == '*'
}

func IsSafe(c byte) bool {
	return !IsBomb(c)
}

func IsValidPosition(x int, y int, matrix [][]byte) bool {
	n := len(matrix)
	if n <= 0 {
		return false
	}
	m := len(matrix[0])

	return x >= 0 && x < n && y >= 0 && y < m
}

// returns bomb number of adjacent cells of the grid
func GetAdjBombNumber(x int, y int, matrix [][]byte) int {
	n := len(matrix)
	if n <= 0 {
		return 0
	}

	m := len(matrix[0])
	if m <= 0 {
		return 0
	}

	cnt := 0
	for i := x - 1; i <= x+1; i++ {
		for j := y - 1; j <= y+1; j++ {
			if i == x && j == y {
				continue
			}
			if IsValidPosition(i, j, matrix) {
				if IsBomb(matrix[i][j]) {
					cnt++
				}
			}
		}
	}

	return cnt
}

func IsValidGrid(matrix [][]byte) bool {
	n := len(matrix)
	if n < 2 {
		PrintLn("Invalid input: n")
		return false
	}

	m := len(matrix[0])
	if m < 2 {
		PrintLn("Invalid input: m")
		return false
	}

	if GetBombNumber(matrix) < 2 {
		PrintLn("Invalid input: bomb count should be >1")
		return false
	}

	return true
}

// get 'n' and 'm' from matrix
func GetGridSize(matrix [][]byte) (int, int) {
	if !IsValidGrid(matrix) {
		return -1, -1
	}
	return len(matrix), len(matrix[0])
}

func GetRevealedMatrix(opened_cells []int, matrix [][]byte) [][]byte {
	n, m := GetGridSize(matrix)
	res := make([][]byte, n)
	for i := 0; i < n; i++ {
		res[i] = make([]byte, m)
		for j := 0; j < m; j++ {
			res[i][j] = 'x'
		}
	}
	for i := 0; i < len(opened_cells); i += 2 {
		x := opened_cells[i]
		y := opened_cells[i+1]
		val := GetAdjBombNumber(x, y, matrix)
		if !IsBomb(matrix[x][y]) {
			res[x][y] = byte('0' + val)
		} else {
			for posx := 0; posx < n; posx++ {
				for posy := 0; posy < m; posy++ {
					if IsBomb(matrix[posx][posy]) {
						res[posx][posy] = '*'
					}
				}
			}
			return res
		}
	}

	return res
}

// AllOpened - проверяет, открыты ли все безопасные ячейки
func AllOpened(opened_cells []int, matrix [][]byte) bool {
	n := len(matrix)
	if n == 0 {
		return false
	}
	m := len(matrix[0])

	// Подсчитываем общее количество безопасных ячеек
	total_safe := 0
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if !IsBomb(matrix[i][j]) {
				total_safe++
			}
		}
	}

	// Количество открытых ячеек
	opened_count := len(opened_cells) / 2

	// Победа, если открыты все безопасные ячейки
	return opened_count >= total_safe
}
