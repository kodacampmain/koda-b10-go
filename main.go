package main

import (
	"fmt"
)

func main() {
	// var hello string = "hello world"
	// hellow := "hello world"
	// var num int8
	// num = 10
	// numz := 10
	// dec := 10.0
	// var des float32 = 10.0
	// isMarried := true

	// const pi float32 = 3.14

	// a := 1
	// b := 2
	// if total := a + b; total != 3 {
	// 	fmt.Print("tidak cocok")
	// } else {
	// 	fmt.Printf("%d + %d = %d\n", a, b, total)
	// 	fmt.Printf("%d / %d = %.10f", a, b, float32(a)/float32(b))
	// }

	// greet()
	// greeting("koda")
	// data := datadiri("Budi", 19)
	// fmt.Println(data)
	// angka := 1
	// bilangan := 2
	// angka, bilangan = swap(angka, bilangan)
	// fmt.Println(angka, bilangan)
	// totalHarga(1, 2, 3)
	// totalHarga(1, 2, 3, 4, 5)

	// fmt.Println("For")
	// for x := 1; x <= 5; x++ {
	// 	fmt.Println(x)
	// }
	// fmt.Println("While")
	// x := 1
	// for x <= 5 {
	// 	fmt.Println(x)
	// 	x++
	// }
	// fmt.Println("Range")
	// for x := range 6 {
	// 	if x > 0 {
	// 		fmt.Println(x)
	// 	}
	// }
	// scanner := bufio.NewScanner(os.Stdin)

	// fmt.Print("Masukkan jumlah kata koda: ")
	// for scanner.Scan() {
	// 	inp := scanner.Text()
	// 	re := regexp.MustCompile(`\D+`)
	// 	if re.Match([]byte(inp)) {
	// 		fmt.Println("invalid input")
	// 		fmt.Print("Masukkan jumlah kata koda: ")
	// 		continue
	// 	}
	// 	count, _ := strconv.Atoi(inp)

	// 	if count == 0 {
	// 		break
	// 	}
	// 	for range count {
	// 		fmt.Println("koda")
	// 	}

	// 	fmt.Print("Masukkan jumlah kata koda: ")
	// }

	// if err := scanner.Err(); err != nil {
	// 	fmt.Println(err.Error())
	// }
	fruits := [3]string{"Mango", "Apple", "Banana"}
	for i, fruit := range fruits {
		fmt.Printf("%d. %s\n", i+1, fruit)
	}
	fmt.Println("=============================================")
	users := []string{"Jamal", "Lala"}
	// var users []int
	// users := make([]int, 0, 5)
	// fmt.Println(users)
	for i, user := range users {
		fmt.Printf("%d. %s\n", i+1, user)
	}
	fmt.Println("=============================================")
	myFavFruits := fruits[:2]
	// fmt.Println(cap(myFavFruits), len(myFavFruits))
	newFavFruits := make([]string, len(myFavFruits))
	copy(newFavFruits, myFavFruits)
	newFavFruits = append(newFavFruits, "Watermelon")
	// myFavFruits = slices.Grow(myFavFruits, 6)
	// fmt.Println(cap(myFavFruits), len(myFavFruits))
	newFavFruits[1] = "Guava"
	for i, fruit := range fruits {
		fmt.Printf("%d. %s\n", i+1, fruit)
	}
	for i, fruit := range newFavFruits {
		fmt.Printf("%d. %s\n", i+1, fruit)
	}
	// slices.Index()
	var angka = make(map[int]string)
	angka[1] = "satu"
	angka[10] = "sepuluh"
	fmt.Println(angka[1])

	// var json = make(map[string]any)
	// json["username"] = "Jason"
	// json["age"] = 23

	// json := map[string]any{
	// 	"username": "Jason",
	// 	"age":      23,
	// }

	var jason = user{}
	jason.username = "Jason"
	jason.age = 23
	jason.gender = "male"

	// yusron := user{
	// 	username: "yusron",
	// 	age:      27,
	// 	gender:   "male",
	// }
}

type user struct {
	username string
	age      uint
	gender   string
}

// func greet() {
// 	fmt.Println("hello world")
// }
// func greeting(name string) {
// 	fmt.Printf("Hello %s", name)
// }
// func datadiri(name string, age uint) string {
// 	return fmt.Sprintf("Nama saya %s\nSaya berumur %d", name, age)
// }
// func swap(a, b int) (out1, out2 int) {
// 	out1 = b
// 	out2 = a
// 	return out1, out2
// }
// func totalHarga(price ...uint) {
// 	fmt.Println(price)
// }
