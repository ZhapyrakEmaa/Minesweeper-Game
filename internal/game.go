package internal

func Reveal(x int, y int, matrix [][]byte, opened_cells *[]int) {
	for i := 0; i < len(*opened_cells); i += 2 {
		if x == (*opened_cells)[i] && y == (*opened_cells)[i+1] {
			return
		}
	}

	*opened_cells = append(*opened_cells, x)
	*opened_cells = append(*opened_cells, y)

	if !IsBomb(matrix[x][y]) && GetAdjBombNumber(x, y, matrix) == 0 {
		if IsValidPosition(x+1, y, matrix) {
			Reveal(x+1, y, matrix, opened_cells)
		}
		if IsValidPosition(x-1, y, matrix) {
			Reveal(x-1, y, matrix, opened_cells)
		}
		if IsValidPosition(x, y-1, matrix) {
			Reveal(x, y-1, matrix, opened_cells)
		}
		if IsValidPosition(x, y+1, matrix) {
			Reveal(x, y+1, matrix, opened_cells)
		}
	}
}

func Over(turns int, is_win bool, matrix [][]byte) {
	if is_win {
		PrintVictory()
	} else {
		PrintGameOver()
	}
	PrintFinalStats(turns, matrix, is_win)
}
