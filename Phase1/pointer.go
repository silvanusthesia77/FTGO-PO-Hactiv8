package phase1

import (
	"fmt"
	"strings"
)

func Pointer() {
	nilai := 4
	nilai1 := &nilai
	fmt.Println("Hasil", nilai)
	fmt.Println("Hasil :", nilai1)
	fmt.Println("Hasil :", *nilai1)
	fmt.Println("Hasil :", &nilai1)
}

func ChangeNumber(number *int) {
	*number = 20
}

func Struc() {
	type Biodata struct {
		Name  string
		Age   int
		Hobby string
	}

	var biodata Biodata
	biodata.Name = "Thoby"
	biodata.Age = 20
	biodata.Hobby = "Football"

	fmt.Println(biodata)
}

func Profil() {
	employee1 := Employee{}
	employee1.person.Name = "Luiz Arthur"
	employee1.person.Age = 24
	employee1.Devision = "Fulstact Web Developer"
	fmt.Printf("%v\n", employee1)

	fmt.Println(strings.Repeat("=", 35))

	player := Player{}
	player.Name = "Junior"
	player.Position = "Left Wing"
	fmt.Println(player)
}

type Person struct {
	Name string
	Age  int
}
type Employee struct {
	Devision string
	person   Person
}
type Player struct {
	Name     string
	Position string
}
