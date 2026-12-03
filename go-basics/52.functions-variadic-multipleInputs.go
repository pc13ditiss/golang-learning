package main
import "fmt"

//here one strign is mandatory 

func printDetails (student string, subjects ...string) {
	fmt.Println("hey", student, "Here are your subjects - ", subjects)
	for _, sub := range subjects {
		fmt.Printf("%s, ", sub)
	}
}

func main () {
	printDetails("Vipul", "CS", "IT", "English")
}