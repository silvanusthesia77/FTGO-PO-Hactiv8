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

	score := 9

	switch {
	case score >= 8:
		fmt.Println("Perfect")
	case score >= 6:
		fmt.Println("Good")
	default:
		fmt.Println("Bad")
	}
}

// 8. Switch with relational operator
