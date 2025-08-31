package data

import (
	_ "embed"
	"encoding/json"
	"log"
)

// Embedded seed JSON
//
//go:embed characters.json
var charactersJSON []byte

//go:embed locations.json
var locationsJSON []byte

//go:embed episodes.json
var episodesJSON []byte

type Character struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Species    string  `json:"species"`
	Type       string  `json:"type"`
	Gender     string  `json:"gender"`
	OriginID   *int64  `json:"originId,omitempty"`
	LocationID *int64  `json:"locationId,omitempty"`
	Image      string  `json:"image"`
	EpisodeIDs []int64 `json:"episodeIds,omitempty"`
	Created    string  `json:"created"`
}

type Location struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Dimension   string  `json:"dimension"`
	Created     string  `json:"created"`
	ResidentIDs []int64 `json:"residentIds,omitempty"`
}

type Episode struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	AirDate      string  `json:"airDate"`
	Episode      string  `json:"episode"`
	CharacterIDs []int64 `json:"characterIds"`
	Created      string  `json:"created"`
}

var (
	characters []Character
	locations  []Location
	episodes   []Episode

	charIndex = map[int64]Character{}
	locIndex  = map[int64]Location{}
	epIndex   = map[int64]Episode{}
)

func init() {
	must := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}

	must(json.Unmarshal(charactersJSON, &characters))
	must(json.Unmarshal(locationsJSON, &locations))
	must(json.Unmarshal(episodesJSON, &episodes))

	// index characters
	for _, c := range characters {
		charIndex[c.ID] = c
	}

	// derive residentIds for each location from character.locationId
	residByLoc := map[int64][]int64{}
	for _, c := range characters {
		if c.LocationID != nil {
			residByLoc[*c.LocationID] = append(residByLoc[*c.LocationID], c.ID)
		}
	}

	// populate residentIds onto locations slice
	for i := range locations {
		if ids, ok := residByLoc[locations[i].ID]; ok {
			locations[i].ResidentIDs = ids
		}
	}

	// build indices for locations and episodes
	for _, l := range locations {
		locIndex[l.ID] = l
	}
	for _, e := range episodes {
		epIndex[e.ID] = e
	}
}

// Characters
func ListCharacters(offset, limit int, name, status string) ([]Character, int) {
	out := make([]Character, 0, len(characters))
	for _, c := range characters {
		if name != "" && c.Name != name {
			continue
		}
		if status != "" && c.Status != status {
			continue
		}
		out = append(out, c)
	}
	total := len(out)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		return []Character{}, total
	}
	end := min(offset+limit, total)
	return out[offset:end], total
}

func GetCharacter(id int64) (Character, bool) { c, ok := charIndex[id]; return c, ok }

// Locations
func ListLocations(offset, limit int, name string) ([]Location, int) {
	out := make([]Location, 0, len(locations))
	for _, l := range locations {
		if name != "" && l.Name != name {
			continue
		}
		out = append(out, l)
	}
	total := len(out)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		return []Location{}, total
	}
	end := min(offset+limit, total)
	return out[offset:end], total
}

func GetLocation(id int64) (Location, bool) { l, ok := locIndex[id]; return l, ok }

// Episodes
func ListEpisodes(offset, limit int, name string) ([]Episode, int) {
	out := make([]Episode, 0, len(episodes))
	for _, e := range episodes {
		if name != "" && e.Name != name {
			continue
		}
		out = append(out, e)
	}
	total := len(out)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		return []Episode{}, total
	}
	end := min(offset+limit, total)
	return out[offset:end], total
}

func GetEpisode(id int64) (Episode, bool) { e, ok := epIndex[id]; return e, ok }
