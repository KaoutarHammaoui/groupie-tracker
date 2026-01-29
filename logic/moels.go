package logic

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

// The API returns this structure
type LocationsResponse struct {
	Index []Location `json:"index"`
}

type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type DatesResponse struct {
	Index []DateInfo `json:"index"`
}

type DateInfo struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type RelationsResponse struct {
	Index []Relation `json:"index"`
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// Combined data for artist detail page
type ArtistDetail struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relations map[string][]string
}