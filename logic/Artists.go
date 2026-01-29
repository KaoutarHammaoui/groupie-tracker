package logic

import (
	"encoding/json"
	"io"
	"net/http"
)

func Artists() ([]Artist, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var artists []Artist
	err = json.Unmarshal(body, &artists)
	return artists, err
}

func Locations() (*LocationsResponse, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var locs LocationsResponse
	err = json.Unmarshal(body, &locs)
	return &locs, err
}

func Dates() (*DatesResponse, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/dates")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var dates DatesResponse
	err = json.Unmarshal(body, &dates)
	return &dates, err
}

func Relations() (*RelationsResponse, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/relation")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var relation RelationsResponse
	err = json.Unmarshal(body, &relation)
	return &relation, err
}

func GetDetails(id int) (*ArtistDetail, error) {
	artists, err := Artists()
	if err != nil {
		return nil, err
	}
	locations, err := Locations()
	if err != nil {
		return nil, err
	}
	relations, err := Relations()
	if err != nil {
		return nil, err
	}
	dates, err := Dates()
	if err != nil {
		return nil, err
	}
	var artist *Artist
	for i := range artists {
		if artists[i].ID == id {
			artist = &artists[i]
			break
		}
	}
	if artist == nil {
		return nil, err
	}
	var artistLocs []string
	var artistDates []string
	var artistrelations map[string][]string

	for _, loc := range locations.Index {
		if loc.ID == id {
			artistLocs = loc.Locations
			break
		}
	}
	if artistLocs == nil {
		return nil, err
	}

	for _, date := range dates.Index {
		if date.ID == id {
			artistDates = date.Dates
			break
		}
	}
	if artistDates == nil {
		return nil, err
	}

	for _, relation := range relations.Index {
		if relation.ID == id {
			artistrelations = relation.DatesLocations
			break

		}
	}
	if artistrelations == nil {
		return nil, err
	}
	return &ArtistDetail{
		Artist: *artist,
		Locations: artistLocs,
		Dates: artistDates,
		Relations: artistrelations,
	},nil
}
