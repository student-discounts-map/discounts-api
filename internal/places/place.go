package places

import (
	"slices"
	"time"
)

const (
	CategoryFood          = "food"
	CategoryCoffee        = "coffee"
	CategoryEntertainment = "entertainment"
	CategoryClothing      = "clothing"
	CategoryEducation     = "education"
	CategorySports        = "sports"
	CategoryOther         = "other"
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
	StatusArchived = "archived"
)

var categories = []string{
	CategoryFood,
	CategoryCoffee,
	CategoryEntertainment,
	CategoryClothing,
	CategoryEducation,
	CategorySports,
	CategoryOther,
}

func IsCategory(value string) bool {
	return slices.Contains(categories, value)
}

type Coords struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Place struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Category       string     `json:"category"`
	Address        string     `json:"address"`
	Location       Coords     `json:"location"`
	DiscountsCount int        `json:"discounts_count"`
	LastVerifiedAt *time.Time `json:"last_verified_at"`
	Status         string     `json:"-"`
}

type BBox struct {
	MinLng float64
	MinLat float64
	MaxLng float64
	MaxLat float64
}

func (b BBox) Contains(point Coords) bool {
	return point.Lng >= b.MinLng && point.Lng <= b.MaxLng &&
		point.Lat >= b.MinLat && point.Lat <= b.MaxLat
}

type Query struct {
	BBox     *BBox
	Category string
	Text     string
	Limit    int
	Offset   int
}

type Store interface {
	Search(query Query) ([]Place, int)
}
