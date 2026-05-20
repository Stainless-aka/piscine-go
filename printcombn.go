package main

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	buildComb([]int{}, n, 0)
}

func buildComb(current []int, remaining int, start int) {
	if remaining == 0 {
		for _, digit := range current {
			z01.PrintRune(rune('0' + digit))
		}
		if current[0] != 10-len(current) {
			z01.PrintRune(',')
			z01.PrintRune(' ')

		}
		return
	}
	for i := start; i <= 9; i++ {
		newCurrent := append(current, i)
		buildComb(newCurrent, remaining-1, i+1)
	}
}

func main() {
	PrintCombN(1)
	z01.PrintRune('\n')
	PrintCombN(3)
	z01.PrintRune('\n')
	PrintCombN(9)
	z01.PrintRune('\n')
}
