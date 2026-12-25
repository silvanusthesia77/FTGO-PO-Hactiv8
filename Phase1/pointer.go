package phase1

import "fmt"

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

type Biodata struct {
	Name  string
	Age   int
	Hobby string
}
