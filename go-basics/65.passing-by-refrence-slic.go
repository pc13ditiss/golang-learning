// slices are passed by refrence by default
// slice itself reference to an underlying array

// maps as well are passed by reference by default

package main
import "fmt"

func modify (s [] int) {
	s[0] = 40
}

func main () {
	slice := [] int{10, 20, 30}
	fmt.Println(slice)
	modify(slice)
	fmt.Println(slice)

}