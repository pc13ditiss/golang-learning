/*
- function is called by directly passing the value of a variable as an argument
- the paramenter is copied into another location of your memory
- so, when accessing or modifying the varibale within your function, only the copy is accessed or modified,
  and original value is never modified
- all basic types (int, float, bool, string, array) are passed by value

Why It Works This Way

In Go, all function arguments are passed by value.

When modify(a) is called, Go copies the string header (a in main) into a new local parameter s inside modify.

s = "world" only reassigns the local copy s inside modify to point to a different string backing data ("world"). It does not change a in main.

That is why both fmt.Println(a) calls print hello

*/

package main
import "fmt"

func modify(s string) {
	s = "Hello Vipul"
}

func main () {
	a := "Vipul"
	fmt.Println(a)
	modify(a)
	fmt.Println(a)
}