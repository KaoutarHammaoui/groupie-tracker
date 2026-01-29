package handlers

import (
	"html/template"
	"net/http"
	"piscine/logic"
)

func Artists(w http.ResponseWriter, r *http.Request) {
	artists,err:=logic.Artists()
	if err!=nil{
		return
	}
    tmpl,err:= template.ParseFiles("templates/home.html")
	if err != nil{
		http.Error(w, "couldn't parse it", http.StatusInternalServerError)
	}
	tmpl.Execute(w,artists)
}
