package internal

import "github.com/alem-platform/ap"

func PrintString(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
}

func PrintLn(s string) {
	PrintString(s)
	ap.PutRune('\n')
}

func PrintInt(n int) {
	if n == 0 {
		PrintString("0")
		return
	}

	sign := ""

	if n < 0 {
		n *= -1
		sign = "-"
	}

	tmp := ""
	for n > 0 {
		tmp = string('0'+n%10) + tmp
		n /= 10
	}

	PrintString(sign + tmp)
}

func PrintMatrix(matrix [][]byte) {
	PrintColoredMatrix(matrix)
	for _, row := range matrix {
		PrintLn(string(row))
	}
}

func ClearTerminal() {
	PrintLn("\033[2J")
}
