package main

import (
	"fmt"
	"net/http"

	"piscine/handlers"
)

func main() {
	http.HandleFunc("/", handlers.Artists)
	http.HandleFunc("/artists", handlers.Artists)
	http.HandleFunc("/artist/", handlers.Artist)
	http.HandleFunc("/artists/", handlers.Artist)

	http.HandleFunc("/artist/{id}", handlers.Artist)
	http.HandleFunc("/artists/{id}", handlers.Artist)
	http.Handle("/design/",
		http.StripPrefix("/design/",
			http.FileServer(http.Dir("design"))))
	fmt.Println("serverer launched on : http://localhost:8080/artists")
	http.ListenAndServe(":8080", nil)
}
