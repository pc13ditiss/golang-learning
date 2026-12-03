/* Recursion is a concept where a function calls itself by direct or indirect means.
The function keeps calling itself until it reaches a base case.

here it is like this 
5 * factorial(4)
5 * (4 * factorial(3))
5 * (4 * (3 * factorial(2)))
5 * (4 * (3 * (2 * factorial(1))))

used to solve a problem where the solution is dependent on the smaller instance of the same problem.
*/

package main
import "fmt"

func factorial(n int) int {
	if n == 1 {
		return 1
	}
	return n * factorial(n-1)
}

func main () {
	n := 5
	result := factorial (n)
	fmt.Println("the factorial of", n,  "is", result)
}