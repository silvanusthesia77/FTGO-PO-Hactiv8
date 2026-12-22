package phase1

import (
	"fmt"
	"math"
	"strings"
)

func Greet(msg string, name []string) string {
	var JoinString = strings.Join(name, " ")
	var PrintSTring = fmt.Sprintf("%s %s", msg, JoinString)
	return PrintSTring
}
func Desimal(d float64) (float64, float64) {
	var circulate = math.Pi * math.Pow(d/2, 2)
	var area = math.Pi * d
	return circulate, area
}

// Function (Predefined return value)
