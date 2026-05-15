package internal

import "crunch02/utils"

const (
	CellHeight     = 3 // Rows per cell
	CellWidth      = 8 // Columns per cell
	GridHorizontal = "_"
	GridVertical   = "│"
	Wall           = "X"
)

func PrintWelcome() { // PrintWelcome -- приветственное сообщение
	PrintLn("╔════════════════════════════════════════╗")
	PrintLn("║       MINESWEEPER GAME v1.0            ║")
	PrintLn("║     Добро пожаловать в Сапёр!          ║")
	PrintLn("╚════════════════════════════════════════╝")
	PrintLn("")
}

func PrintGoodBye() { // PrintGoodBye -- пока-пока
	PrintLn("Спасибо за игру! До новых встреч! ")
}

func PrintInstructions() { // PrintInstructions -- инструкции по игре
	PrintLn("КАК ИГРАТЬ:")
	PrintLn("   • Введите координаты: СТРОКА СТОЛБЕЦ (например: 1 1)")
	PrintLn("   • Числа показывают количество бомб рядом")
	PrintLn("   • Откройте все ячейки без бомб, чтобы победить")
	PrintLn("")
}

func PrintInputPrompt() { // PrintInputPrompt -- подсказка для ввода поля
	PrintLn("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	PrintLn("ВВОД ИГРОВОГО ПОЛЯ:")
	PrintLn("")
	PrintLn("   Сначала введите размеры (высота ширина):")
	PrintLn("   Пример: 5 5")
	PrintLn("")
	PrintLn("      Минимальный размер: 3×3")
	PrintLn("      Минимум бомб: 2")
	PrintLn("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	PrintString("Введите размеры поля: ")
}
func PrintModePrompt() {
	PrintLn("Введите 1 для самостоятельного ввода поля")
	PrintLn("Введите 2 и мы сгенерируем его сами")
	PrintString("Режим игры: ")
}

func PrintBoardWithHeaders(matrix [][]byte) { // PrintBoardWithHeaders -- выводит поле с красивыми заголовками
	n := len(matrix)
	if n == 0 {
		return
	}
	m := len(matrix[0])

	PrintLn("")
	PrintLn("═══════════════════════════════════════")

	PrintString("    ") // Заголовок столбцов
	for j := 0; j < m; j++ {
		PrintString(utils.Itoa(j+1) + " ")
	}
	PrintLn("")

	PrintString("   ")
	for j := 0; j < m; j++ {
		PrintString("──")
	}
	PrintLn("")

	// -- строки поля
	for i := 0; i < n; i++ {
		// -- номер строки
		if i+1 < 10 {
			PrintString(" ")
		}
		PrintString(utils.Itoa(i+1) + " │")

		// -- ячейки строки
		for j := 0; j < m; j++ {
			c := matrix[i][j]
			PrintString(ColorByteString(c) + " ")
		}
		PrintLn("")
	}

	PrintLn("═══════════════════════════════════════")
	PrintLn("")
}

// PadRight pads a string to the right with spaces to reach the desired width
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s[:width] // Truncate if too long
	}
	spaces := make([]byte, width-len(s))
	for i := range spaces {
		spaces[i] = ' ' // ASCII space
	}
	return s + string(spaces)
}

// PadLeft pads a string to the left with spaces to reach the desired width
func PadLeft(s string, width int) string {
	if len(s) >= width {
		return s[:width] // Truncate if too long
	}
	spaces := make([]byte, width-len(s))
	for i := range spaces {
		spaces[i] = ' ' // ASCII space
	}
	return string(spaces) + s
}

func PrintBoardWithHeaders_NEW(matrix [][]byte) {
	n := len(matrix)
	m := len(matrix[0])

	totalHeight := n*CellHeight + 1
	totalWidth := m*CellWidth + 1

	maze := make([][]rune, totalHeight)
	for y := 0; y < totalHeight; y++ {
		maze[y] = make([]rune, totalWidth)
	}

	PrintLn("")
	// print top numbering
	for i := 1; i <= m; i++ {
		numStr := utils.Itoa(i)
		paddedNum := PadLeft(numStr, 8) // Right-align to 8 spaces
		PrintString(paddedNum)
	}
	PrintLn("")

	for y := 0; y < totalHeight; y++ {
		// left numbering
		if y%CellHeight == 2 {
			numStr := utils.Itoa(y/CellHeight + 1)
			paddedNum := PadRight(numStr, 3) // Left-align to 3 spaces
			PrintString(paddedNum)
		} else {
			PrintString("   ") // space for non-numbered rows
		}

		for x := 0; x < totalWidth; x++ {
			switch {
			case y == 0:
				if y == 0 && (x == 0 || x == totalWidth-1) {
					PrintString(" ")
				} else {
					PrintString(GridHorizontal)
				}
			case x%8 == 0:
				PrintString(GridVertical)
			default:
				// These for variable compute the currect value from the matrix
				// and the relative position from the top-left of the cell
				cellY := (y - 1) / CellHeight // adjust for the top border
				cellX := x / CellWidth
				inCellY := (y - 1) % CellHeight // adjust for the top border
				inCellX := x % CellWidth
				if inCellY+1 > 0 && inCellX > 0 && inCellX < CellWidth && cellY < n && cellX < m {
					color := GetColor(matrix[cellY][cellX])
					switch matrix[cellY][cellX] {
					case 'x': // wall
						PrintString(Colorize(Wall, color))
					case '0':
						if inCellY == 2 {
							PrintString(GridHorizontal)
						} else {
							PrintString(" ")
						}
					case '1', '2', '3', '4', '5', '6', '7', '8', '9':
						// Display number in center (second row, middle column)
						if inCellY == 1 && inCellX == CellWidth/2 {
							PrintString(Colorize(string(matrix[cellY][cellX]), color))
						} else if inCellY == 2 {
							PrintString(GridHorizontal)
						} else {
							PrintString(" ")
						}
					case '*':
						if inCellY == 1 && inCellX == CellWidth/2 {
							PrintString(Colorize("*", color))
						} else if inCellY == 2 {
							PrintString(GridHorizontal)
						} else {
							PrintString(" ")
						}
					default:
						PrintString(" ") // empty cell
					}
				} else {
					PrintString(" ")
				}
			}
		}
		PrintLn("")

	}
}

func PrintCoordinatePrompt(moves int) { // PrintCoordinatePrompt -- подсказка для ввода координат
	PrintString("➤ Ход #" + utils.Itoa(moves+1) + " | Введите координаты (строка столбец): ")
}

func PrintInvalidInput() { // PrintInvalidInput -- сообщение об ошибке ввода
	PrintLn(Colorize("Некорректный ввод!", Red))
	PrintLn("   Подсказка: введите два числа через пробел")
	PrintLn("   Пример: 1 1 (первая строка, первый столбец)")
	PrintLn("")
}

func PrintGameStats(moves int, matrix [][]byte, opened_cells []int) { // PrintGameStats -- stats в процессе игры
	n, m := GetGridSize(matrix)
	total_cells := n * m
	bombs := GetBombNumber(matrix)
	safe_cells := total_cells - bombs
	opened := len(opened_cells) / 2
	progress := 100
	if safe_cells != 0 {
		progress = (opened * 100) / safe_cells
	} else {
		PrintLn("\nВсё поле в бомбах!")
	}
	progress_str := "│ Ходов: " + utils.Itoa(moves) +
		" | Открыто: " + utils.Itoa(opened) + "/" + utils.Itoa(safe_cells) +
		" | Прогресс: " + utils.Itoa(progress) + "%" + " │"
	progress_len := len(progress_str)

	line := ""
	for i := 0; i+26 < progress_len; i++ {
		line += "─"
	}

	PrintLn("┌" + line + "┐")
	PrintLn(progress_str)

	PrintLn("└" + line + "┘")
	PrintLn("")
}

func PrintVictory() { // PrintVictory -- сообщение о победе
	PrintLn("")
	PrintLn(Colorize("╔════════════════════════════════════════╗", Green))
	PrintLn(Colorize("║                                        ║", Green))
	PrintLn(Colorize("║                ПОБЕДА!                 ║", Bold+Green))
	PrintLn(Colorize("║                                        ║", Green))
	PrintLn(Colorize("║   Вы открыли все безопасные ячейки!    ║", Green))
	PrintLn(Colorize("║                                        ║", Green))
	PrintLn(Colorize("╚════════════════════════════════════════╝", Green))
	PrintLn("")
}

func PrintGameOver() { // PrintGameOver -- сообщение о поражении
	PrintLn("")
	PrintLn(Colorize("╔════════════════════════════════════════╗", Red))
	PrintLn(Colorize("║                                        ║", Red))
	PrintLn(Colorize("║               GAME OVER!               ║", Bold+Red))
	PrintLn(Colorize("║                                        ║", Red))
	PrintLn(Colorize("║        Вы подорвались на бомбе!        ║", Red))
	PrintLn(Colorize("║                                        ║", Red))
	PrintLn(Colorize("╚════════════════════════════════════════╝", Red))
	PrintLn("")
}

func PrintFinalStats(turns int, matrix [][]byte, is_win bool) { // PrintFinalStats -- final stats
	n, m := GetGridSize(matrix)
	bombs := GetBombNumber(matrix)

	PrintLn("СТАТИСТИКА ИГРЫ:")
	PrintLn("   • Размер поля: " + utils.Itoa(n) + "×" + utils.Itoa(m))
	PrintLn("   • Количество бомб: " + utils.Itoa(bombs))
	PrintLn("   • Сделано ходов: " + utils.Itoa(turns))

	if is_win {
		PrintLn("   • Результат: " + Colorize("ПОБЕДА ✓", Green))
	} else {
		PrintLn("   • Результат: " + Colorize("ПОРАЖЕНИЕ ✗", Red))
	}
	PrintLn("")
}

func ClearScreen() { // ClearScreen -- очистка экрана (опцион.)
	PrintString("\033[H\033[2J")
	// Альтернативно можно использовать несколько переносов строк
	// for i := 0; i < 50; i++ {
	//     PrintLn("")
	// }
}

func PrintSeparator() { // PrintSeparator -- разделитель секций
	PrintLn("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}
