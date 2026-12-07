package main
import "fmt"

func main () {
	var i *int
	var s *string

	fmt.Println(i)
	fmt.Println(s)                 //output = <nil> <nil>    the zero value of a pointer is nil
}