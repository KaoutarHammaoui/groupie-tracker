package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"piscine/logic"
)

func Artist(w http.ResponseWriter, r *http.Request) {
	var idfetcheed string
	if strings.HasPrefix(r.URL.Path, "/artists/") {
		idfetcheed = strings.TrimPrefix(r.URL.Path, "/artists/")
	} else if strings.HasPrefix(r.URL.Path, "/artist/") {
		idfetcheed = strings.TrimPrefix(r.URL.Path, "/artist/")
	}

	if idfetcheed == "" {
		return
	}
	id, err := strconv.Atoi(idfetcheed)
	if err != nil {
		http.Error(w, "cn't cnvert", http.StatusSeeOther)
		return
	}
	ArtistDetail, err := logic.GetDetails(id)
	if err != nil {
		http.Error(w, "can't get details", http.StatusSeeOther)
		return
	}
	
	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		http.Error(w, "cn't parse it", http.StatusSeeOther)
		return
	}
	tmpl.Execute(w, ArtistDetail)
}
