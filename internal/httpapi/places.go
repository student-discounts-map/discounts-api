package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/student-discounts-map/discounts-api/internal/places"
)

const (
	defaultPlacesLimit = 200
	maxPlacesLimit     = 500
	maxSearchTextRunes = 100
)

var errInvalidBBox = errors.New("Параметр bbox должен иметь вид minLng,minLat,maxLng,maxLat в допустимых границах")

func listPlaces(logger *slog.Logger, store places.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := parsePlacesQuery(r.URL.Query())
		if err != nil {
			writeError(logger, w, http.StatusBadRequest, err.Error())
			return
		}

		items, total := store.Search(query)
		if items == nil {
			items = []places.Place{}
		}

		w.Header().Set("X-Total-Count", strconv.Itoa(total))
		writeJSON(logger, w, http.StatusOK, items)
	}
}

func parsePlacesQuery(values url.Values) (places.Query, error) {
	query := places.Query{Limit: defaultPlacesLimit}

	if raw := values.Get("bbox"); raw != "" {
		bbox, err := parseBBox(raw)
		if err != nil {
			return places.Query{}, err
		}
		query.BBox = &bbox
	}

	if category := values.Get("category"); category != "" {
		if !places.IsCategory(category) {
			return places.Query{}, errors.New("Неизвестная категория")
		}
		query.Category = category
	}

	query.Text = strings.TrimSpace(values.Get("q"))
	if utf8.RuneCountInString(query.Text) > maxSearchTextRunes {
		return places.Query{}, errors.New("Параметр q длиннее 100 символов")
	}

	if raw := values.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > maxPlacesLimit {
			return places.Query{}, errors.New("Параметр limit должен быть числом от 1 до 500")
		}
		query.Limit = limit
	}

	if raw := values.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return places.Query{}, errors.New("Параметр offset должен быть неотрицательным числом")
		}
		query.Offset = offset
	}

	return query, nil
}

func parseBBox(raw string) (places.BBox, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 4 {
		return places.BBox{}, errInvalidBBox
	}

	var numbers [4]float64
	for i, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return places.BBox{}, errInvalidBBox
		}
		numbers[i] = value
	}

	bbox := places.BBox{MinLng: numbers[0], MinLat: numbers[1], MaxLng: numbers[2], MaxLat: numbers[3]}
	valid := inRange(bbox.MinLng, -180, 180) && inRange(bbox.MaxLng, -180, 180) &&
		inRange(bbox.MinLat, -90, 90) && inRange(bbox.MaxLat, -90, 90) &&
		bbox.MinLng <= bbox.MaxLng && bbox.MinLat <= bbox.MaxLat
	if !valid {
		return places.BBox{}, errInvalidBBox
	}
	return bbox, nil
}

func inRange(value, low, high float64) bool {
	return value >= low && value <= high
}
