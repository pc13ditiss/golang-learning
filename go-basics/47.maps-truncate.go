package main
import "fmt"

func main () {
	codes := map[string]string{"en": "English", "hi": "Hindi", "jp": "Japanese"}
	for key := range codes {
		delete(codes, key)                //1. iterating over a map & deleting each key one-by-one
	}
	fmt.Println(codes)

	lang := map[string]string{"en": "English", "hi": "Hindi", "jp": "Japanese"}
    lang = make(map[string]string)        //2. reintilizing with an empty map

	fmt.Println(lang)  
}

//Truncating means clearing all the elements from a map