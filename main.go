package main

import (
	"crunch02/internal"
	"crunch02/utils"
	"crunch02/generator"
)

func main() {
	// 1. Приветствие
	internal.PrintWelcome()
	internal.PrintInstructions()

	// 2. Ввод мода
	is_valid_mode := false
	mode := 0
	for mode == 0 {
		internal.PrintModePrompt()
		is_valid_mode, mode = internal.ScanfMode()
		if !is_valid_mode {
			internal.PrintLn("Некорректный режим игры. Попробуйте ещё раз")
			continue
		}
		break
	}

	// 3. Ввод поля
	internal.PrintInputPrompt()

	is_valid, n, m := internal.ScanfNM()
	if !is_valid {
		internal.PrintLn(internal.Colorize("❌ Ошибка при вводе размеров!", internal.Red))
		return
	}

	matrix := [][]byte{}

	if mode == 1 {
		internal.PrintLn("")
		internal.PrintLn("Теперь введите " + utils.Itoa(n) + " строк по " + utils.Itoa(m) + " символов:")

		is_valid, matrix = internal.ScanMatrix(n, m)
		if !is_valid {
			internal.PrintLn(internal.Colorize("❌ Ошибка при вводе поля!", internal.Red))
			return
		}
	} else {
		matrix = generator.GenerateGrid(n, m)
	}

	// 4. Начало игры
	internal.PrintLn("")
	internal.PrintLn(internal.Colorize("✓ Поле успешно загружено!", internal.Green))
	internal.PrintSeparator()
	internal.PrintLn(internal.Colorize("🎮 ИГРА НАЧИНАЕТСЯ!", internal.Bold+internal.Cyan))
	internal.PrintSeparator()

	player_alive := true
	turns := 0
	opened_cells := []int{}

	// Показываем начальное поле
	revealed_matrix := internal.GetRevealedMatrix(opened_cells, matrix)
	internal.PrintBoardWithHeaders_NEW(revealed_matrix)

	// 5. Игровой цикл
	for player_alive {
		// Статистика
		internal.PrintGameStats(turns, matrix, opened_cells)

		// Ввод координат
		x, y := internal.ScanPlayerTurn(turns)

		// Валидация
		if !internal.IsValidPosition(x, y, matrix) {
			internal.PrintInvalidInput()
			continue
		}
		if turns == 0 && internal.IsBomb(matrix[x][y]) {
			if mode == 2 {
				matrix = generator.GenerateSafeGrid(n, m, x, y)
			} else {
				success := true
				success, matrix = generator.Regenerate(matrix, x, y)
				if !success {
					internal.PrintLn("Невозможно переставить бомбу!")
				}
			}
		}

		// Проверка: уже открыта?
		already_opened := false
		for i := 0; i < len(opened_cells); i += 2 {
			if x == opened_cells[i] && y == opened_cells[i+1] {
				already_opened = true
				break
			}
		}

		if already_opened {
			internal.PrintLn(internal.Colorize("⚠️  Эта ячейка уже открыта! Выберите другую.", internal.Yellow))
			internal.PrintLn("")
			continue
		}

		turns++

		// Открытие ячейки
		internal.Reveal(x, y, matrix, &opened_cells)

		// Обновление поля
		revealed_matrix := internal.GetRevealedMatrix(opened_cells, matrix)

		// Проверка на бомбу
		if internal.IsBomb(matrix[x][y]) {
			internal.PrintLn("")
			internal.PrintBoardWithHeaders_NEW(revealed_matrix)
			internal.Over(turns, false, matrix)
			break
		}

		// Проверка на победу
		if internal.AllOpened(opened_cells, matrix) {
			internal.PrintLn("")
			internal.PrintBoardWithHeaders_NEW(revealed_matrix)
			internal.Over(turns, true, matrix)
			break
		}

		// Показываем обновленное поле
		internal.PrintLn("")
		internal.PrintLn(internal.Colorize("✓ Ячейка открыта!", internal.Green))
		internal.PrintBoardWithHeaders_NEW(revealed_matrix)
	}

	// 6. Прощание
	internal.PrintGoodBye()
}
