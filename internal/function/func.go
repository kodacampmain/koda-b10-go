package function

import "fmt"

func greet() {
	fmt.Println("hello world")
}
func greeting(name string) {
	fmt.Printf("Hello %s", name)
}
func datadiri(name string, age uint) string {
	return fmt.Sprintf("Nama saya %s\nSaya berumur %d", name, age)
}
func swap(a, b int) (out1, out2 int) {
	out1 = b
	out2 = a
	return out1, out2
}
func totalHarga(price ...uint) {
	fmt.Println(price)
}
