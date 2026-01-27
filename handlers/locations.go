package handlers

import (
	"html/template"
	"net/http"
)

func Locations(w http.ResponseWriter, r *http.Request) {
tmpl,err:=template.ParseFiles("templates/locations.html")
if err!=nil{
	http.Error(w,"cn't redirect to it",http.StatusSeeOther)
	return
}
tmpl.Execute(w,nil)
}
