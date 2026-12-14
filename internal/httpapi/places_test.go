package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/student-discounts-map/discounts-api/internal/places"
)

func testPlaceStore() places.Store {
	return places.NewMemoryStore([]places.Place{
		{ID: "a", Name: "Кофейня А", Category: places.CategoryCoffee, Address: "Лесной проспект, 1", Location: places.Coords{Lat: 60.00, Lng: 30.30}, DiscountsCount: 2, Status: places.StatusApproved},
		{ID: "b", Name: "Кофейня Б", Category: places.CategoryCoffee, Address: "Гражданский проспект, 2", Location: places.Coords{Lat: 60.01, Lng: 30.31}, DiscountsCount: 1, Status: places.StatusApproved},
		{ID: "c", Name: "Столовая", Category: places.CategoryFood, Address: "Лесной проспект, 3", Location: places.Coords{Lat: 60.02, Lng: 30.32}, DiscountsCount: 1, Status: places.StatusApproved},
		{ID: "d", Name: "Кофейня на модерации", Category: places.CategoryCoffee, Address: "Лесной проспект, 4", Location: places.Coords{Lat: 60.00, Lng: 30.30}, Status: places.StatusPending},
	})
}

func getPlaces(query string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/places?"+query, nil)

	NewRouter(discardLogger, testConfig(), testPlaceStore()).ServeHTTP(rec, req)
	return rec
}

func TestListPlaces(t *testing.T) {
	rec := getPlaces("")

	if rec.Code != http.StatusOK {
		t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type: получили %q", got)
	}
	if got := rec.Header().Get("X-Total-Count"); got != "3" {
		t.Errorf("X-Total-Count: получили %q, ожидали 3", got)
	}

	var items []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("тело ответа не является списком: %s", rec.Body.String())
	}
	if len(items) != 3 {
		t.Fatalf("мест в ответе: получили %d, ожидали 3", len(items))
	}

	for _, key := range []string{"id", "name", "category", "address", "location", "discounts_count", "last_verified_at"} {
		if _, ok := items[0][key]; !ok {
			t.Errorf("в месте нет поля %s", key)
		}
	}
	if _, ok := items[0]["status"]; ok {
		t.Error("внутреннее поле status попало в ответ")
	}
}

func TestListPlacesFilters(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantNames []string
		wantTotal string
	}{
		{"категория", "category=coffee", []string{"Кофейня А", "Кофейня Б"}, "2"},
		{"поиск по тексту", "q=" + url.QueryEscape("столовая"), []string{"Столовая"}, "1"},
		{"границы карты", "bbox=30.305,60.005,30.315,60.015", []string{"Кофейня Б"}, "1"},
		{"вторая страница", "limit=1&offset=1", []string{"Кофейня Б"}, "3"},
		{"нет совпадений", "category=sports", []string{}, "0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := getPlaces(tc.query)

			if rec.Code != http.StatusOK {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("X-Total-Count"); got != tc.wantTotal {
				t.Errorf("X-Total-Count: получили %q, ожидали %q", got, tc.wantTotal)
			}

			var items []struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil || items == nil {
				t.Fatalf("тело ответа не является списком: %s", rec.Body.String())
			}
			names := make([]string, 0, len(items))
			for _, item := range items {
				names = append(names, item.Name)
			}
			if !slices.Equal(names, tc.wantNames) {
				t.Errorf("места: получили %v, ожидали %v", names, tc.wantNames)
			}
		})
	}
}

func TestListPlacesInvalidParams(t *testing.T) {
	queries := []string{
		"bbox=1,2,3",
		"bbox=a,b,c,d",
		"bbox=30,60,29,61",
		"bbox=30,95,31,96",
		"bbox=NaN,0,1,1",
		"category=pizza",
		"limit=0",
		"limit=501",
		"limit=abc",
		"offset=-1",
		"q=" + strings.Repeat("a", 101),
	}

	for _, query := range queries {
		t.Run(query, func(t *testing.T) {
			rec := getPlaces(query)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusBadRequest)
			}
			if got := decodeError(t, rec).Code; got != "BAD_REQUEST" {
				t.Errorf("code: получили %s, ожидали BAD_REQUEST", got)
			}
		})
	}
}
