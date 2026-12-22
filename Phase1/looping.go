package phase1

import (
	"fmt"
	"strings"
)

func Looping() {
	// Loopings (first way of looping)
	for i := 0; i < 5; i++ {
		fmt.Println("Angka :", i)
	}

	var j = 0

	for j < 3 {
		fmt.Println("Angka j :", j)
		j++
	}

	// Loopings (third way of looping)

	var k = 0

	for {
		fmt.Println("Angka k :", k)
		k++
		if k == 3 {
			break
		}
	}

	// Loopings (break and continue keywords)
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			continue
		}
		if i > 8 {
			break
		}
		fmt.Println("Modulus :", i)
	}

	fmt.Println(strings.Repeat("=", 35))
	for i := 0; i < 4; i++ {
		for j := i; j < 4; j++ {
			fmt.Print(j, " ")
		}
		fmt.Println()
	}
	// Loopings (Label)
outerloop:

	for i := 0; i < 4; i++ {
		fmt.Println("Perulangan Ke-", i+1)
		for j := 0; j < 4; j++ {
			if i == 3 {
				break outerloop
			}
			fmt.Print(j, " ")
		}
		fmt.Print("\n")
	}

}
