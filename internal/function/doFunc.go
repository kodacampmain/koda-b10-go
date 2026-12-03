package function

import "fmt"

func RunFunc() {
	greet()
	greeting("koda")
	data := datadiri("Budi", 19)
	fmt.Println(data)
	angka := 1
	bilangan := 2
	angka, bilangan = swap(angka, bilangan)
	fmt.Println(angka, bilangan)
	totalHarga(1, 2, 3)
	totalHarga(1, 2, 3, 4, 5)
}
