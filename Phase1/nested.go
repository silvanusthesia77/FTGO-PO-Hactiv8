package phase1

import "fmt"

func Nasted() {
	var score int = 2

	if score > 7 {
		switch {
		case score > 8:
			fmt.Println("Perfect")
		default:
			fmt.Println("Good Job")
		}
	} else {
		if score > 5 {
			fmt.Println("Good")
		} else if score > 3 {
			fmt.Println("Keep Trying")
		} else {
			fmt.Println("Never Give Up")
		}

	}
}
