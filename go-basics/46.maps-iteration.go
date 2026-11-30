package main
import "fmt"

func main () {
	codes := map[string]string{"en": "English", "hi": "Hindi", "jp": "Japanese"}
	for key, value := range codes {
		fmt.Println(key, "=>", value) 
	}
}

// for looping and iteration over a map, the range expression returns the key and value fmt.Println(key, "=>", value) 
// for arrays and slices, it returns the index and element itself
// for maps it returns us the key and the value