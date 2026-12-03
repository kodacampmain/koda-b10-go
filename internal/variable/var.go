package variable

import "fmt"

func Variable() {
	// var hello string = "hello world"
	// hellow := "hello world"
	// var num int8
	// num = 10
	// numz := 10
	// dec := 10.0
	// var des float32 = 10.0
	// isMarried := true

	const pi float32 = 3.14

	a := 1
	b := 2
	if total := a + b; total != 3 {
		fmt.Print("tidak cocok")
	} else {
		fmt.Printf("%d + %d = %d\n", a, b, total)
		fmt.Printf("%d / %d = %.10f", a, b, float32(a)/float32(b))
	}
}
