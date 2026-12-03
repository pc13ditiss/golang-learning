/* Anonymous function is a function that is declared without any named identifier to refer to it

They can refer accept inputs and outputs, just as standard functions do 
They are generally used for containing functionality that need notto be named and is possibly for a very short-term use.

*/

package main
import "fmt"

func main () {
	x := func(a int, b int) int {
		return a*b                   
	}                             //(20, 30)
    fmt.Printf("%T \n", x)
	fmt.Println(x(20,30))        // we can replace this with fmt.Println(x)
}