package phase1

import (
	"fmt"
	"math"
	"strings"
)

func Greet(msg string, name []string) string {
	JoinString := strings.Join(name, " ")
	PrintSTring := fmt.Sprintf("%s %s", msg, JoinString)
	return PrintSTring
}

func Desimal(d float64) (float64, float64) {
	circulate := math.Pi * math.Pow(d/2, 2)
	area := math.Pi * d
	return circulate, area
}

func Centimeter(d float64) (Area float64, Cerculate float64) {
	Area = math.Pi * math.Pow(d/2, 2)
	Cerculate = math.Pi * d
	return
}

func Print(name ...string) []map[string]string {
	var reault []map[string]string
	for i, v := range name {
		hasil := fmt.Sprintf("Student %d", i+1)
		temp := map[string]string{
			hasil: v,
		}
		reault = append(reault, temp)
	}
	return reault
}

func Numbers(numbers ...int) int {
	total := 0
	for _, v := range numbers {
		total += v
	}
	return total
}

func Printout(name string, favfood ...string) {
	FavFood := strings.Join(favfood, "")
	fmt.Println("My Names is :", name)
	fmt.Println("My Names FavFood :", FavFood)
}

// Function (Variadic function #2)

// Function (Predefined return value)
