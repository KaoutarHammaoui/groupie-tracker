package main

import (
	"fmt"
	"net/http"
	"piscine/handlers"
)

func main() {
	http.HandleFunc("/home", handlers.Home)
	http.HandleFunc("/artists",handlers.Artists)
	http.HandleFunc("/dates",handlers.Dates)
	http.HandleFunc("/relations",handlers.Relation)
	http.HandleFunc("/locations",handlers.Locations)
	fmt.Println("serverer launched on : http://localhost:8080/home")
	http.ListenAndServe(":8080",nil)
}
