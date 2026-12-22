package phase1

import (
	"fmt"
	"strings"
)

func Condition() {
	CurrentYear := 2026

	if age := CurrentYear - 2015; age < 17 {
		fmt.Println("Kembali Lain Waktu")
	} else {
		fmt.Println("Selamat Datang")
	}
	fmt.Println(strings.Repeat("#", 35))

	score := 4

	switch {
	case score >= 8:
		fmt.Println("Perfect")
	case score >= 6:
		fmt.Println("Good")
	default:
		fmt.Println("Bad")
	}

	switch {
	case score == 8:
		fmt.Println("Selamat Anda Lulus 'Sempurna'")
	case (score < 7) && (score > 5):
		fmt.Println("Not Bad")
	default:
		{
			fmt.Println("Buruk Coba Lago")
			fmt.Println("Come Back Stronger")
		}
	}

	fmt.Println(strings.Repeat("#", 35))
	// Switch (fallthrough keyword)

	switch {
	case score == 8:
		fmt.Println("Almost Perfect")
	case (score < 8) && (score > 5):
		fmt.Println("Not Bad")
	case score == 4:
		fmt.Println("Worst")
		fallthrough
	default:
		{
			fmt.Println("Try Again")
			fmt.Println("Come Back Stronger")
		}
	}
}

// 10. Nested Conditions
