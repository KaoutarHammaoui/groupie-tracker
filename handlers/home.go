package handlers

import (
	"html/template"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {

		options := r.FormValue("options")
		switch options {
		case "artists":
			http.Redirect(w, r, "/artists", http.StatusSeeOther)
			return

		case "dates":
			http.Redirect(w, r, "/dates", http.StatusSeeOther)
			return

		case "relations":
			http.Redirect(w, r, "/relations", http.StatusSeeOther)
			return

		case "locations":
			http.Redirect(w, r, "/locations", http.StatusSeeOther)
			return
		}
	}
	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
