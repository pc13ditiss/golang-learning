package main
import "fmt"

func main () {
	i := 10
	fmt.Printf("%T %v \n", &i, &i)
	fmt.Printf("%T %v \n", *(&i), *(&i))
}

/* 
Use fmt.Println() for everyday examples. 
Use fmt.Printf() whenever you need format specifiers such as %T, %v, or %d.
*/