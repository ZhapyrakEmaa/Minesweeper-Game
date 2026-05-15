package internal

import "fmt"

func ScanfNM() (bool, int, int) {
	var n, m int
	var extra string
	readn, err := fmt.Scanf("%d %d%s", &n, &m, &extra)
	if err != nil && readn == 0 {
		PrintLn("Incorrect input: " + err.Error())
		return false, 0, 0
	}
	if readn != 2 {
		PrintLn("Incorrect number of scanned parameters")
		return false, 0, 0
	}
	if n <= 2 || m <= 2 {
		PrintLn("n and m should be >= 3")
		return false, 0, 0
	}
	if n * m >= 1000000 {
		PrintLn("n and m are too big")
		return false, 0, 0
	}

	return true, n, m
}

func ScanfMode() (bool, int) {
	var mode string

	readn, err := fmt.Scanf("%s", &mode)

	if err != nil {
		PrintLn("Incorrect input: " + err.Error())
		return false, 0
	}

	if readn != 1 {
		PrintLn("Unexpected characters after number")
		return false, 0
	}

	if mode != "1" && mode != "2" {
		PrintLn("Mode must be 1 or 2")
		return false, 0
	}

	if mode == "1" {
		return true, 1
	}

	return true, 2
}


func ScanMatrix(n int, m int) (bool, [][]byte) {
	matrix := make([][]byte, n)

	for i := 0; i < n; i++ {
		s := ""
		_, err := fmt.Scanf("%s", &s)
		if len(s) != m {
			PrintLn("Wrong column size")
			return false, [][]byte{}
		}
		if err != nil {
			PrintLn("Wrong column" + err.Error())
			return false, [][]byte{}
		}
		for j := 0; j < m; j++ {
			if s[j] != '.' && s[j] != '*' {
				PrintLn("Invalid character: " + string(s[j]))
				return false, [][]byte{}
			}
			matrix[i] = append(matrix[i], s[j])
		}
	}

	if n < 3 || m < 3 {
		PrintLn("Invalid input: too small grid")
		return false, [][]byte{}
	}
	if GetBombNumber(matrix) < 2 {
		PrintLn("Invalid input: too low bomb number")
		return false, [][]byte{}
	}
	if n * m == GetBombNumber(matrix) {
		PrintLn("Invalid input: too much bombs!")
		return false, [][]byte{}
	}

	return true, matrix
}

func ScanPlayerTurn(moves int) (int, int) {
	PrintCoordinatePrompt(moves)
	var x, y int
	var extra string
	readn, err := fmt.Scanf("%d %d%s", &x, &y, &extra)
	if err != nil && readn == 0 {
		return -1, -1
	}
	if readn != 2 {
		return -1, -1
	}
	// Конвертация из 1-based в 0-based индексирование
	return x - 1, y - 1
}
