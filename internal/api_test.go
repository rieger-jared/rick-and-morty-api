package internal_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	characters "rick-and-morty-api/internal/characters"
	"rick-and-morty-api/internal/data"
	episodes "rick-and-morty-api/internal/episodes"
	healthz "rick-and-morty-api/internal/healthz"
	locations "rick-and-morty-api/internal/locations"
	ratelimit "rick-and-morty-api/internal/platform/ratelimit"

	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	healthz.Mount(r)
	characters.Mount(r)
	locations.Mount(r)
	episodes.Mount(r)
	return r
}

func doReq(r *gin.Engine, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Characters

func TestCharactersListBasic(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/characters", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var got []data.Character
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("expected some characters, got 0")
	}
	if w.Header().Get("ETag") == "" {
		t.Errorf("expected ETag header for list")
	}
	if w.Header().Get("Cache-Control") == "" {
		t.Errorf("expected Cache-Control header for list")
	}
	if link := w.Header().Get("Link"); link == "" {
		// With small dataset and default limit, last link still expected
		t.Errorf("expected Link header to be set")
	}
}

func TestCharactersListPagination(t *testing.T) {
	r := newRouter()
	// First page with limit=1
	w1 := doReq(r, http.MethodGet, "/api/v1/characters?limit=1", nil)
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w1.Code)
	}
	var p1 []data.Character
	_ = json.Unmarshal(w1.Body.Bytes(), &p1)
	if len(p1) != 1 {
		t.Fatalf("expected 1 item on first page, got %d", len(p1))
	}
	link1 := w1.Header().Get("Link")
	if !strings.Contains(link1, "rel=\"next\"") {
		t.Errorf("expected next link on first page, got %q", link1)
	}
	if !strings.Contains(link1, "limit=1") {
		t.Errorf("expected limit param in links, got %q", link1)
	}

	// Second page offset=1
	w2 := doReq(r, http.MethodGet, "/api/v1/characters?offset=1&limit=1", nil)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}
	var p2 []data.Character
	_ = json.Unmarshal(w2.Body.Bytes(), &p2)
	if len(p2) != 1 {
		t.Fatalf("expected 1 item on second page, got %d", len(p2))
	}
	link2 := w2.Header().Get("Link")
	if !strings.Contains(link2, "rel=\"prev\"") || !strings.Contains(link2, "rel=\"first\"") || !strings.Contains(link2, "rel=\"last\"") {
		t.Errorf("expected prev, first, and last links on second page, got %q", link2)
	}
}

func TestCharacterGetETagAndConditional(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/characters/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var ch struct {
		data.Character
		LocationName *string `json:"locationName,omitempty"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &ch); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if ch.ID != 1 {
		t.Fatalf("expected id 1, got %d", ch.ID)
	}
	et := w.Header().Get("ETag")
	if et == "" {
		t.Fatalf("expected ETag header on item")
	}
	// Conditional GET
	w2 := doReq(r, http.MethodGet, "/api/v1/characters/1", map[string]string{"If-None-Match": et})
	if w2.Code != http.StatusNotModified {
		t.Fatalf("expected 304, got %d", w2.Code)
	}
}

func TestCharacterIncludeLocation(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/characters/1?include=location", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var ch struct {
		data.Character
		LocationName *string `json:"locationName,omitempty"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &ch); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if ch.LocationName == nil || *ch.LocationName == "" {
		t.Fatalf("expected locationName to be present")
	}
}

// Locations

func TestLocationsListBasic(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/locations", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var got []data.Location
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("expected some locations, got 0")
	}
	if w.Header().Get("ETag") == "" {
		t.Errorf("expected ETag header for list")
	}
	if w.Header().Get("Cache-Control") == "" {
		t.Errorf("expected Cache-Control header for list")
	}
}

func TestLocationsListPagination(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/locations?limit=1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var p1 []data.Location
	_ = json.Unmarshal(w.Body.Bytes(), &p1)
	if len(p1) != 1 {
		t.Fatalf("expected 1 item, got %d", len(p1))
	}
	if link := w.Header().Get("Link"); !strings.Contains(link, "rel=\"next\"") {
		t.Errorf("expected next link, got %q", link)
	}
}

func TestLocationGetETagAndConditional(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/locations/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var loc data.Location
	_ = json.Unmarshal(w.Body.Bytes(), &loc)
	if loc.ID != 1 {
		t.Fatalf("expected id 1, got %d", loc.ID)
	}
	et := w.Header().Get("ETag")
	if et == "" {
		t.Fatalf("expected ETag header")
	}
	w2 := doReq(r, http.MethodGet, "/api/v1/locations/1", map[string]string{"If-None-Match": et})
	if w2.Code != http.StatusNotModified {
		t.Fatalf("expected 304, got %d", w2.Code)
	}
}

// Episodes

func TestEpisodesListBasic(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/episodes", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var got []data.Episode
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("expected some episodes, got 0")
	}
	if w.Header().Get("ETag") == "" {
		t.Errorf("expected ETag header for list")
	}
	if w.Header().Get("Cache-Control") == "" {
		t.Errorf("expected Cache-Control header for list")
	}
}

func TestEpisodesListPagination(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/episodes?limit=1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var p1 []data.Episode
	_ = json.Unmarshal(w.Body.Bytes(), &p1)
	if len(p1) != 1 {
		t.Fatalf("expected 1 item, got %d", len(p1))
	}
	if link := w.Header().Get("Link"); !strings.Contains(link, "rel=\"next\"") {
		t.Errorf("expected next link, got %q", link)
	}
}

func TestEpisodeGetETagAndConditional(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/api/v1/episodes/1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var ep data.Episode
	_ = json.Unmarshal(w.Body.Bytes(), &ep)
	if ep.ID != 1 {
		t.Fatalf("expected id 1, got %d", ep.ID)
	}
	et := w.Header().Get("ETag")
	if et == "" {
		t.Fatalf("expected ETag header")
	}
	w2 := doReq(r, http.MethodGet, "/api/v1/episodes/1", map[string]string{"If-None-Match": et})
	if w2.Code != http.StatusNotModified {
		t.Fatalf("expected 304, got %d", w2.Code)
	}
}

func newRateLimitedAPIRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	// Tight limiter for test: burst=2, rate=0 means two allowed immediately, then 429
	r.Use(ratelimit.RateLimit(0.0, 2.0, "/api/v1"))
	characters.Mount(r)
	locations.Mount(r)
	episodes.Mount(r)
	return r
}

func doReqRL(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Verifies rate limiting behavior at the API level for /api/v1 endpoints.
func TestAPIRateLimiterCharactersList(t *testing.T) {
	r := newRateLimitedAPIRouter()

	w1 := doReqRL(r, "/api/v1/characters")
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 on first request, got %d", w1.Code)
	}
	w2 := doReqRL(r, "/api/v1/characters")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on second request, got %d", w2.Code)
	}
	w3 := doReqRL(r, "/api/v1/characters")
	if w3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on third request, got %d", w3.Code)
	}
}

func TestHealthz(t *testing.T) {
	r := newRouter()
	w := doReq(r, http.MethodGet, "/healthz", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got := strings.TrimSpace(w.Body.String()); !strings.Contains(got, "ok") {
		t.Fatalf("expected body to contain 'ok', got %q", got)
	}
}
