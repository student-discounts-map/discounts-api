package places

import (
	"slices"
	"strings"
)

type MemoryStore struct {
	items []Place
}

func NewMemoryStore(items []Place) *MemoryStore {
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b Place) int {
		if byName := strings.Compare(a.Name, b.Name); byName != 0 {
			return byName
		}
		return strings.Compare(a.ID, b.ID)
	})
	return &MemoryStore{items: sorted}
}

func (s *MemoryStore) Search(query Query) ([]Place, int) {
	needle := strings.ToLower(query.Text)
	matched := make([]Place, 0)

	for _, place := range s.items {
		if place.Status != StatusApproved {
			continue
		}
		if query.Category != "" && place.Category != query.Category {
			continue
		}
		if query.BBox != nil && !query.BBox.Contains(place.Location) {
			continue
		}
		if needle != "" && !containsText(place, needle) {
			continue
		}
		matched = append(matched, place)
	}

	total := len(matched)
	start := min(query.Offset, total)
	end := min(start+query.Limit, total)

	page := make([]Place, 0, end-start)
	page = append(page, matched[start:end]...)
	return page, total
}

func containsText(place Place, needle string) bool {
	return strings.Contains(strings.ToLower(place.Name), needle) ||
		strings.Contains(strings.ToLower(place.Address), needle)
}
