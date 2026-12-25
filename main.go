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

	// var are float64 = 5
	// circulate, area := phase1.Desimal(are)
	// fmt.Println(circulate)
	// fmt.Println(area)

	// fmt.Println(strings.Repeat("#", 35))

	// var resault float64 = 5
	// panjang, luas := phase1.Centimeter(resault)
	// fmt.Println("Panjang :", panjang)
	// fmt.Println("Luas :", luas)

	// fmt.Println(strings.Repeat("#", 35))
	// printOut := phase1.Print("Luiz", "Arthur", "Khandamy")
	// fmt.Println(printOut)
	// fmt.Println(strings.Repeat("#", 35))

	// hasill := phase1.Numbers(1, 2, 3, 4, 5, 6, 7, 8)
	// fmt.Println(hasill)

	// fmt.Println(strings.Repeat("#", 35))
	// phase1.Printout("Luiz", "Nasi Goreng ", "Ika Kuah ", "Pizza ", "Bergur")
	// phase1.Pointer()
	/*
		a := 10
		fmt.Println("Before :", a)
		phase1.ChangeNumber(&a)
		fmt.Println("After :", a)
	*/

	var biodata phase1.Biodata
	biodata.Name = "Thoby"
	biodata.Age = 20
	biodata.Hobby = "Football"
	fmt.Println(biodata.Name)
	fmt.Println(biodata.Age)
	fmt.Println(biodata.Hobby)
}

// 3===15 : Struct (Initializing struct)
