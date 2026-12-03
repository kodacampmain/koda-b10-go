package main

import (
	"fmt"

	"github.com/kodacampmain/koda-b10-go/internal/function"
	"github.com/kodacampmain/koda-b10-go/internal/user"
	"github.com/kodacampmain/koda-b10-go/internal/variable"
)

func main() {
	variable.Variable()
	function.RunFunc()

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

	var jason user.User
	jason.Username = "Jason"
	jason.Age = 23
	jason.Gender = "male"

	fmt.Println(jason)

	// yusron := user{
	// 	username: "yusron",
	// 	age:      27,
	// 	gender:   "male",
	// }
}
