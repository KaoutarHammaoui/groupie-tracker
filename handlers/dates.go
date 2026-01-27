package handlers

import (
	"html/template"
	"net/http"
)

func Dates(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/dates.html")
	if err != nil {
		http.Error(w, "cn't open it", http.StatusSeeOther)
	}
	tmpl.Execute(w, nil)
}
