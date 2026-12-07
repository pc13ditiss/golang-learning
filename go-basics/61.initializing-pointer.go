/*
var <pointer_name> *<data_type> = &<variable_name>
*/

package main 
import "fmt"

func main () {
	s := "vipul"
	var name *string = &s
	fmt.Println(name)
	fmt.Println(s)

	c := &s
	fmt.Println(c)
//pointers are teh variables that stores the memory address of other variable

}