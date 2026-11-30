package main
import "fmt"

func main () {
	codes := map[string]string{"en": "English", "hi": "Hindi", "cg": "Chhattisgarhi"}
	codes["jp"] = "Japanese"           // adding new key-value pair
	fmt.Println(codes)
    
	codes["en"] = "English language"   // updating the key-value pair. Go overwrites it. Program executed line by line, learnt here
    fmt.Println(codes)
}