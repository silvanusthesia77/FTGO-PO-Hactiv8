package phase1

import (
	"fmt"
	"strings"
)

func BelajarConst() {
	const AppName = "Aplikasi Jual"
	fmt.Println(AppName)

	fmt.Println("\n", strings.Repeat("=", 35), "\n")
	var value = 2 + 2*3
	fmt.Println(value)

	var firstCondition bool = 2 < 3
	var secondCondition bool = "Joy" == "joy"
	var thirdCondition bool = 10 != 9
	var fourCondition bool = 11 > 11.3
	fmt.Println(firstCondition)
	fmt.Println(secondCondition)
	fmt.Println(thirdCondition)
	fmt.Println(fourCondition)

	fmt.Println("\n", strings.Repeat("=", 35), "\n")

	var wright = true
	var wrong = false
	var wrongandwright = wright && wrong
	fmt.Println(wrongandwright)
	var wrongOrwright = wright || wrong
	fmt.Println(wrongOrwright)
	var wrongRevernse = !wrong
	fmt.Printf("!left \t\t(%t) \n", wrongRevernse)
}

//  33 Array
