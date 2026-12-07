/* 
Dereferencing a pointer means accessing or modifying the actual value stored at the memory address held by a pointer.

syntax
*<pointer_name>

Can we modify the original value?
Yes!

*p = 50
fmt.Println(x) // 50
This modifies the original variable x through its pointer

Keeping in mind:
- &x → Get the address of x.
- p → Stores the address of x.
- *p → Access the value at that address.
- *p = 50 → Modify the value at that address.

*/

package main
import "fmt"

func main() {
    s := "hello"                     //string s which stored the value as hello
	fmt.Printf("%T %v \n" , s, s)    //print the data type and value of a string s
	ps := &s                         //creating a pointer for storing address of variable s
	*ps = "world"                      //changinf teh value of s using derefrencing operator with our pointer
	fmt.Printf("%T %v \n" , s, s)    //again, print the data type and value of a string s
} 