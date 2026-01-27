package handlers

import (
	"html/template"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	
	if r.Method == http.MethodGet {
		tmpl, _ := template.ParseFiles("templates/home.html")
		tmpl.Execute(w, nil)
		return
	}
	options := r.FormValue("options")
	switch options {
	case "artists":
		http.Redirect(w, r, "/artists", http.StatusSeeOther)

	case "dates":
		http.Redirect(w, r, "/dates", http.StatusSeeOther)

	case "reletions":
		http.Redirect(w, r, "/relations", http.StatusSeeOther)

	case "locations":
		http.Redirect(w, r, "/locations", http.StatusSeeOther)

	default:
		http.Redirect(w, r, "/home", http.StatusSeeOther)

	}

}
