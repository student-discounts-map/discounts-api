package places

import (
	"regexp"
	"slices"
	"testing"
)

func testItems() []Place {
	return []Place{
		{ID: "1", Name: "Кофейня Зерно", Category: CategoryCoffee, Address: "Лесной проспект, 10", Location: Coords{Lat: 60.00, Lng: 30.30}, Status: StatusApproved},
		{ID: "2", Name: "Столовая", Category: CategoryFood, Address: "Гражданский проспект, 5", Location: Coords{Lat: 60.01, Lng: 30.31}, Status: StatusApproved},
		{ID: "3", Name: "Кофе с собой", Category: CategoryCoffee, Address: "ул. Кофейная, 1", Location: Coords{Lat: 60.02, Lng: 30.32}, Status: StatusApproved},
		{ID: "4", Name: "Новая кофейня", Category: CategoryCoffee, Address: "Лесной проспект, 12", Location: Coords{Lat: 60.00, Lng: 30.30}, Status: StatusPending},
		{ID: "5", Name: "Закрытая", Category: CategoryFood, Address: "Лесной проспект, 14", Location: Coords{Lat: 60.00, Lng: 30.30}, Status: StatusArchived},
	}
}

func ids(items []Place) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.ID)
	}
	return result
}

func TestSearch(t *testing.T) {
	tests := []struct {
		name      string
		query     Query
		wantIDs   []string
		wantTotal int
	}{
		{"только одобренные в порядке названий", Query{Limit: 100}, []string{"3", "1", "2"}, 3},
		{"категория", Query{Category: CategoryCoffee, Limit: 100}, []string{"3", "1"}, 2},
		{"поиск по названию без учета регистра", Query{Text: "КОФЕЙНЯ", Limit: 100}, []string{"1"}, 1},
		{"поиск по адресу", Query{Text: "кофейная", Limit: 100}, []string{"3"}, 1},
		{"границы карты", Query{BBox: &BBox{MinLng: 30.305, MinLat: 60.005, MaxLng: 30.315, MaxLat: 60.015}, Limit: 100}, []string{"2"}, 1},
		{"сочетание фильтров", Query{Category: CategoryCoffee, Text: "зерно", Limit: 100}, []string{"1"}, 1},
		{"вторая страница", Query{Limit: 1, Offset: 1}, []string{"1"}, 3},
		{"смещение за пределами списка", Query{Limit: 10, Offset: 10}, []string{}, 3},
		{"нет совпадений", Query{Category: CategorySports, Limit: 100}, []string{}, 0},
	}

	store := NewMemoryStore(testItems())

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			items, total := store.Search(tc.query)

			if items == nil {
				t.Fatal("вместо пустого списка получили nil")
			}
			if got := ids(items); !slices.Equal(got, tc.wantIDs) {
				t.Errorf("места: получили %v, ожидали %v", got, tc.wantIDs)
			}
			if total != tc.wantTotal {
				t.Errorf("всего: получили %d, ожидали %d", total, tc.wantTotal)
			}
		})
	}
}

func TestSampleStore(t *testing.T) {
	uuidPattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	items, total := NewSampleStore().Search(Query{Limit: 1000})

	if total < 10 || total > 15 {
		t.Errorf("одобренных мест: получили %d, ожидали от 10 до 15", total)
	}

	seen := make(map[string]bool)
	for _, item := range items {
		if !uuidPattern.MatchString(item.ID) {
			t.Errorf("идентификатор %q не похож на UUID", item.ID)
		}
		if seen[item.ID] {
			t.Errorf("идентификатор %q повторяется", item.ID)
		}
		seen[item.ID] = true

		if !IsCategory(item.Category) {
			t.Errorf("у места %q неизвестная категория %q", item.Name, item.Category)
		}
		if item.Location.Lat < 59.9 || item.Location.Lat > 60.1 || item.Location.Lng < 30.2 || item.Location.Lng > 30.5 {
			t.Errorf("место %q вне района Петербурга: %v", item.Name, item.Location)
		}
	}
}
