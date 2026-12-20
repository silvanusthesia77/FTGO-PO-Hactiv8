package phase1

import (
	"fmt"
	"strings"
)

func Slice() {
	/*
		fruits := []string{"Apple", "Banana", "Menggo"}
		_ = fruits

		var Data = make([]string, 3)
		Data = append(Data, "Biba", "Junior", "Thoby")
		fmt.Println(Data)

		// Slice (append function with ellipsis)
		fruit1 := []string{"Apple", "Menggo", "Banana"}
		fruit2 := []string{"Pineaple", "Start Fruits", " Salak"}
		fruit1 = append(fruit1, fruit2...) // di copy dari fruit2 kedalam fruit1
		fmt.Println(fruit1)
		fmt.Println(fruit2)

		// Slice (copy function)

		var data_siswa = []string{"Luiz", "Arthur", "Encap"}
		var data_siswa1 = []string{"thoby", "junior", "parviddya"}
		var resault = copy(data_siswa, data_siswa1)
		fmt.Println(resault)

		// Slice (slicing)

		var data_siswa2 = []string{"Luiz", "Arthur", "Endy", "Encap", "Kandamy"}
		fmt.Println(data_siswa2[2:])
		slicing := data_siswa2[:2]
		fmt.Println(slicing)

		// Slice (combining slicing and append)
		fruit3 := []string{"Apple", "Manggo", "Strowberry", "Banana", "Grapes", "Water Mellon"}
		hasil := append(fruit3[2:], "Rambutan")
		fmt.Println(hasil)

		// Slice (backing array)

		var data_player = []string{"Biba", "thoby", "junior", "Luiz", "arthur"}
		var data_player1 = data_player[2:]
		data_player1[1] = "Reza"
		fmt.Println(data_player1)

	*/

	var fruit []string = []string{"Menggo", "Pineaple", "Apple", "Orange", "watermellon", "Startfruit"}
	fmt.Println("fruit cap :", cap(fruit))
	fmt.Println("fruit len :", len(fruit))
	fmt.Println(strings.Repeat("#", 35))
	var fruit1 []string = fruit[2:]
	fmt.Println("fruit cap :", cap(fruit1))
	fmt.Println("fruit len :", len(fruit1))
	fmt.Println(strings.Repeat("=", 35))
	var fruit2 = fruit[1:]
	fmt.Println("fruit cap :", cap(fruit2))
	fmt.Println("fruit len :", len(fruit2))

	fmt.Println(strings.Repeat("#", 35))
	cars := []string{"Nizan", "Honda", "Suzuki", "Yamaha", "Nizzan"}
	newCars := []string{}
	newCars = append(newCars, cars[1:]...)
	newCars[1] = "Jaguar"
	fmt.Println(cars)
	fmt.Println(newCars)
}

// Slice (cap function)
