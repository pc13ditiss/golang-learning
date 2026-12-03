//variadic fucntions are functions that accept a variable number of arguments 
//in GO it is possible to pass a varying number of arguments of the same type as refrenced in the function signature
// here we can pass zero or more integers for the input 

//to declare a variadic function, the type of the final parameter is preceded by an ellipis "..."
/*
 func functionName(numbers ...int) {
    // function body
}

func functionName(str string, numbers ...int) {
    // function body
}

here in the above examples the variadic functions is placed towards the end
*/

package main
import "fmt"

func sumNumbers(numbers ...int) int {
	sum := 0
	for _, value :=range numbers{
		sum += value
	}
	return sum
}

func main () {
	fmt.Println(sumNumbers())
	fmt.Println(sumNumbers(10))
	fmt.Println(sumNumbers(10, 20, 30))
	fmt.Println(sumNumbers(10, 20, 40, 50 ))

}