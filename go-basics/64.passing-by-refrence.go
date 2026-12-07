/*

-Go supports pointers, allowing you to pass references to values within program.
- in call by reference/pointer, the address of the variable is passed into the function cal as the actual parameter.
- All the operations in the function are performed on the value stored at the address of the actual parameter.
  Hence the modified value gets stored at the same address.

- slices and maps are passed by reference by default 

*/

package main
import "fmt"

func modify (s *string) {
	*s = "Hello Vipul"
}

func main () {
	a := "Vipul"
	fmt.Println(a)
	modify(&a)
	fmt.Println(a)
}