package handlers

import (
	"html/template"
	"net/http"

	"piscine/logic"
)

func Locs(w http.ResponseWriter, r *http.Request) {
	loc, err := logic.Locations()
	if err != nil {
		return
	}
	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		return
	}
	tmpl.Execute(w, loc)
}
