package main
import "fmt"

func main () {
	codes := map[string]int{"en": 6, "hi": 2, "cg": 3}
	value, found := codes["en"]
	fmt.Println(found, value)
	value, found = codes["fr"] 			// we get zero, if the key value is not defined 
										// first is the value, second value is optional, which is boolean that indicates if the key exists.
	fmt.Println(found, value)
}