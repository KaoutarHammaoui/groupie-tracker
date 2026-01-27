package handlers

import (
	"html/template"
	"net/http"
)

func Artists(w http.ResponseWriter, r *http.Request) {
    tmpl,err:= template.ParseFiles("/templates/artists.html")
	if err != nil{
		http.Error(w, "couldn't parse it", http.StatusInternalServerError)
	}
	tmpl.Execute(w,nil)
}
