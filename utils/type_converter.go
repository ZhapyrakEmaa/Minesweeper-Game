package utils

func Itoa(n int) string {
	if n == 0 {
		return "0"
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

	return sign + tmp
}
