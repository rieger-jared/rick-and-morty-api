package main

import (
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"

    data "rick-and-morty-api/internal/data"

    rickandmorty "github.com/pitakill/rickandmortyapigowrapper"
)

func main() {
    outDir := flag.String("out", "internal/data", "output directory for JSON files")
    pretty := flag.Bool("pretty", true, "pretty-print JSON output")
    flag.Parse()

    if err := run(*outDir, *pretty); err != nil {
        log.Fatal(err)
    }
}

func run(outDir string, pretty bool) error {
    if _, err := os.Stat(outDir); errors.Is(err, os.ErrNotExist) {
        if err := os.MkdirAll(outDir, 0o755); err != nil {
            return fmt.Errorf("creating out dir: %w", err)
        }
    }

    log.Println("Sync: fetching locations…")
    locations, err := fetchAllLocations()
    if err != nil {
        return fmt.Errorf("fetch locations: %w", err)
    }

    log.Println("Sync: fetching episodes…")
    episodes, err := fetchAllEpisodes()
    if err != nil {
        return fmt.Errorf("fetch episodes: %w", err)
    }

    log.Println("Sync: fetching characters…")
    characters, err := fetchAllCharacters()
    if err != nil {
        return fmt.Errorf("fetch characters: %w", err)
    }

    // Sort consistently by ID for stable output
    sort.Slice(locations, func(i, j int) bool { return locations[i].ID < locations[j].ID })
    sort.Slice(episodes, func(i, j int) bool { return episodes[i].ID < episodes[j].ID })
    sort.Slice(characters, func(i, j int) bool { return characters[i].ID < characters[j].ID })

    // Write files
    if err := writeJSON(filepath.Join(outDir, "locations.json"), locations, pretty); err != nil {
        return fmt.Errorf("write locations.json: %w", err)
    }
    if err := writeJSON(filepath.Join(outDir, "episodes.json"), episodes, pretty); err != nil {
        return fmt.Errorf("write episodes.json: %w", err)
    }
    if err := writeJSON(filepath.Join(outDir, "characters.json"), characters, pretty); err != nil {
        return fmt.Errorf("write characters.json: %w", err)
    }

    log.Printf("Sync: done. Wrote %d locations, %d episodes, %d characters\n", len(locations), len(episodes), len(characters))
    return nil
}

func fetchAllLocations() ([]data.Location, error) {
    out := make([]data.Location, 0, 256)

    page := 1
    for {
        opts := map[string]interface{}{"page": page}
        resp, err := rickandmorty.GetLocations(opts)
        if err != nil {
            return nil, err
        }
        for _, l := range resp.Results {
            out = append(out, data.Location{
                ID:          int64(l.ID),
                Name:        l.Name,
                Type:        l.Type,
                Dimension:   l.Dimension,
                Created:     l.Created,
                ResidentIDs: parseIDsFromURLs(l.Residents),
            })
        }
        if resp.Info.Next == "" {
            break
        }
        page++
    }
    return out, nil
}

func fetchAllEpisodes() ([]data.Episode, error) {
    out := make([]data.Episode, 0, 256)

    page := 1
    for {
        opts := map[string]interface{}{"page": page}
        resp, err := rickandmorty.GetEpisodes(opts)
        if err != nil {
            return nil, err
        }
        for _, e := range resp.Results {
            out = append(out, data.Episode{
                ID:           int64(e.ID),
                Name:         e.Name,
                AirDate:      e.Air_Date,
                Episode:      e.Episode,
                CharacterIDs: parseIDsFromURLs(e.Characters),
                Created:      e.Created,
            })
        }
        if resp.Info.Next == "" {
            break
        }
        page++
    }
    return out, nil
}

func fetchAllCharacters() ([]data.Character, error) {
    out := make([]data.Character, 0, 1024)

    page := 1
    for {
        opts := map[string]interface{}{"page": page}
        resp, err := rickandmorty.GetCharacters(opts)
        if err != nil {
            return nil, err
        }
        for _, c := range resp.Results {
            var originIDPtr, locationIDPtr *int64
            if id, ok := parseIDFromURL(c.Origin.URL); ok {
                v := int64(id)
                originIDPtr = &v
            }
            if id, ok := parseIDFromURL(c.Location.URL); ok {
                v := int64(id)
                locationIDPtr = &v
            }
            out = append(out, data.Character{
                ID:         int64(c.ID),
                Name:       c.Name,
                Status:     c.Status,
                Species:    c.Species,
                Gender:     c.Gender,
                OriginID:   originIDPtr,
                LocationID: locationIDPtr,
                EpisodeIDs: parseIDsFromURLs(c.Episode),
                Created:    c.Created,
            })
        }
        if resp.Info.Next == "" {
            break
        }
        page++
    }
    return out, nil
}

func writeJSON(path string, v any, pretty bool) error {
    var (
        b   []byte
        err error
    )
    if pretty {
        b, err = json.MarshalIndent(v, "", "  ")
    } else {
        b, err = json.Marshal(v)
    }
    if err != nil {
        return err
    }
    // Ensure trailing newline for nicer diffs
    if len(b) == 0 || b[len(b)-1] != '\n' {
        b = append(b, '\n')
    }
    return os.WriteFile(path, b, 0o644)
}

func parseIDsFromURLs(urls []string) []int64 {
    ids := make([]int64, 0, len(urls))
    for _, u := range urls {
        if id, ok := parseIDFromURL(u); ok {
            ids = append(ids, int64(id))
        }
    }
    sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
    return ids
}

func parseIDFromURL(u string) (int, bool) {
    if u == "" {
        return 0, false
    }
    // Take last non-empty segment after '/'
    segs := strings.Split(strings.TrimRight(u, "/"), "/")
    if len(segs) == 0 {
        return 0, false
    }
    last := segs[len(segs)-1]
    id, err := strconv.Atoi(last)
    if err != nil {
        return 0, false
    }
    return id, true
}

