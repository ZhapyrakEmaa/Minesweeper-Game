package internal

// ANSI color codes
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
)

func Colorize(text string, color string) string {           // Colorize -- окрашивает текст в ук-ый цвет
	return color + text + Reset
}

func GetNumberColor(num byte) string {                     // GetNumberColor -- возв-ет цвет для числа  (кол-во соседних бомб)
	switch num {
	case '1':
		return Blue
	case '2':
		return Green
	case '3':
		return Red
	case '4':
		return Purple
	case '5':
		return Yellow
	case '6':
		return Cyan
	case '7':
		return Bold + Red
	case '8':
		return Bold + Purple
	default:
		return Reset
	}
}

func ColorByte(c byte) byte {                                   // ColorByte -- возв-ет цветной символ для  вывода
	  return c                                                              // не может вернуть цветной byte(use ColorByteString for it )
}

func ColorByteString(c byte) string {                           // ColorByteString -- возв-ет цветную строку для символа
	if c >= '1' && c <= '8' {
		color := GetNumberColor(c)
		return Colorize(string(c), color)
	}
	if c == '*' {
		return Colorize("*", Red)
	}
	return string(c)
}

func GetColor(c byte) string {                           // GetColor -- возв-ет цвет для строки по клетке
	if c >= '1' && c <= '8' {
		return GetNumberColor(c)
	}
	if c == '*' {
		return Red
	}
	return Reset
}

func PrintColoredMatrix(matrix [][]byte) {                       // PrintColoredMatrix -- выводит матрицу с цветными числами
	for _, row := range matrix {
		for _, c := range row {
			PrintString(ColorByteString(c))
		}
		PrintString("\n")
	}
}