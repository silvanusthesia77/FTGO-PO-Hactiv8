package phase1

import (
	"fmt"
	"strings"
)

func Array() {
	var DataSiswa = [4]string{"Wanus", "Junior", "Reza", "Luiz"}
	for _, v := range DataSiswa {
		fmt.Println(v)
	}
	var integer [4]int
	integer = [4]int{1, 2, 3, 4}
	fmt.Println(integer)

	// Array Modify:

	var nana = [4]string{"Junior", "Luiz", "Reza", "Arthur"}
	nana[1] = "Biba"

	fmt.Println(nana)

	fmt.Println(strings.Repeat("#", 35))

	var fruits = [5]string{"Manggo", "Banana", "Apple", "Grapes", "Melon"}
	for index, value := range fruits {
		fmt.Println(index, value)
	}

	for i := 0; i < len(fruits); i++ {
		fmt.Println(i, fruits[i])
	}

	fmt.Println(strings.Repeat("=", 35))

	var Blance = [2][3]string{{"thoby", "junior", "Parviddya"}, {"Luiz", "Arthur", "Kandamy"}}
	for _, v := range Blance {
		for _, value := range v {
			fmt.Println(value)
		}
	}
}
