package main
import "fmt"

func main () {
	codes := map[string]string{"en": "English", "hi": "Hindi", "cg": "Chhattisgarhi"}
	fmt.Println(codes)
	delete(codes, "en") 			//delete(map_name, "<key>")
	fmt.Println(codes)
}