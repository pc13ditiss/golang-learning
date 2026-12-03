package main
import "fmt"

//we can return multiple values in a single line of statement

func operations (a int, b int) (int, int) {
	sum := a+b
	diff := a-b
	return sum, diff   //we can return multiple values in a single line of statement

/* func operations (a int, b int) (sum int, diff int) {
	sum = a+b
	diff = a-b
	return               we can do it like this also, for code readability golang provides this facility
	*/
}
func main () {
	sum, diff := operations (20, 10)
	fmt.Println(diff, sum)
}

/* Remember these three concepts:

- Arguments: 20, 10 — values passed into the function.
- Parameters: a, b — variables receiving those values.
- Return values: 30, 10 — results sent back to the caller.

The most important concept: main() calls operations(), waits for its return values, 
and then continues executing the next statement.


*/