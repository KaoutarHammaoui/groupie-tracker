package handlers

import (
	"html/template"
	"net/http"
)

func Relation(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/relation.html")
	if err != nil {
		http.Error(w, "cn't open it", http.StatusSeeOther)
		return
	}
	tmpl.Execute(w, nil)
}
