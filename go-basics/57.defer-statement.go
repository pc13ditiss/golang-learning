/*

Defer statement - 
      a defer statement delays teh execution of a function until teh surrounding function returns
	
	  The deferred call's arguments are evaluated immediately but the fuction call is not executed
	  until the surrounding function return

*/

package main
import "fmt"

func printName (str string) {
	fmt.Println(str)
}

func printRollNo (rno int) {
	fmt.Println(rno)
}

func printAddress (adr string) {
	fmt.Println(adr)
}

func main () {
	printName("Vipul")
	defer printRollNo(37)
	defer printAddress("Banglore")
}


