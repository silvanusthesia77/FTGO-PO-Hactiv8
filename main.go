package main

import (
	"fmt"

	phase1 "github.com/silvanusthesia77/FTGO-PO-Hactiv8/Phase1"
)

func main() {
	// phase1.BelajarString()
	// phase1.BelajarVariable()
	// phase1.DataTypes()
	// phase1.BelajarConst()
	// phase1.Array()
	// phase1.Slice()
	// phase1.Condition()
	// phase1.Nasted()
	// phase1.Looping()
	// phase1.Funct("thoby", 20)
	/*
		var name = []string{"thoby", "Luiz", "Junir"}
		var resault = phase1.Greet("Hi,... ", name)
		fmt.Println(resault)
	*/

	var are float64 = 5
	var circulate, area = phase1.Desimal(are)
	fmt.Println(circulate)
	fmt.Println(area)

}
