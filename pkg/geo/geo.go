package geo

import (
	"errors"
	"math"
)

const (
	EarthRadiusMeters = 6371000.0
	MinLatitude       = -90.0
	MaxLatitude       = 90.0
	MinLongitude      = -180.0
	MaxLongitude      = 180.0
)

var ErrInvalidLatitude = errors.New("latitude must be between -90 and 90")
var ErrInvalidLongitude = errors.New("longitude must be between -180 and 180")
var ErrInvalidRadius = errors.New("radius must be positive")

type Point struct {
	Latitude  float64
	Longitude float64
}

type Bounds struct {
	MinLatitude  float64
	MinLongitude float64
	MaxLatitude  float64
	MaxLongitude float64
}

type GeoJSONPoint struct {
	Type        string    `json:"type" bson:"type"`
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
}

type GeoJSONPolygon struct {
	Type        string        `json:"type" bson:"type"`
	Coordinates [][][]float64 `json:"coordinates" bson:"coordinates"`
}

func ValidLatitude(lat float64) bool {
	return !math.IsNaN(lat) && !math.IsInf(lat, 0) && lat >= MinLatitude && lat <= MaxLatitude
}

func ValidLongitude(lng float64) bool {
	return !math.IsNaN(lng) && !math.IsInf(lng, 0) && lng >= MinLongitude && lng <= MaxLongitude
}

func ValidatePoint(lat, lng float64) error {
	if !ValidLatitude(lat) {
		return ErrInvalidLatitude
	}
	if !ValidLongitude(lng) {
		return ErrInvalidLongitude
	}
	return nil
}

func ToGeoJSONPoint(p Point) GeoJSONPoint {
	return GeoJSONPoint{
		Type:        "Point",
		Coordinates: []float64{p.Longitude, p.Latitude},
	}
}

func FromGeoJSONPoint(g GeoJSONPoint) (Point, error) {
	if len(g.Coordinates) < 2 {
		return Point{}, errors.New("geojson point requires two coordinates")
	}
	p := Point{Longitude: g.Coordinates[0], Latitude: g.Coordinates[1]}
	if err := ValidatePoint(p.Latitude, p.Longitude); err != nil {
		return Point{}, err
	}
	return p, nil
}

func HaversineMeters(a, b Point) float64 {
	lat1 := a.Latitude * math.Pi / 180
	lat2 := b.Latitude * math.Pi / 180
	dLat := (b.Latitude - a.Latitude) * math.Pi / 180
	dLng := (b.Longitude - a.Longitude) * math.Pi / 180

	sinLat := math.Sin(dLat / 2)
	sinLng := math.Sin(dLng / 2)
	h := sinLat*sinLat + math.Cos(lat1)*math.Cos(lat2)*sinLng*sinLng
	return 2 * EarthRadiusMeters * math.Asin(math.Min(1, math.Sqrt(h)))
}

func DistanceKm(a, b Point) float64 {
	return HaversineMeters(a, b) / 1000
}

func WithinRadius(center, point Point, radiusKm float64) bool {
	if radiusKm <= 0 {
		return false
	}
	return DistanceKm(center, point) <= radiusKm
}

func BoundingBox(center Point, radiusKm float64) Bounds {
	if radiusKm <= 0 {
		return Bounds{
			MinLatitude:  center.Latitude,
			MaxLatitude:  center.Latitude,
			MinLongitude: center.Longitude,
			MaxLongitude: center.Longitude,
		}
	}
	latDelta := radiusKm / 111.32
	lngDelta := radiusKm / (111.32 * math.Cos(center.Latitude*math.Pi/180))
	if math.IsNaN(lngDelta) || math.IsInf(lngDelta, 0) || lngDelta <= 0 {
		lngDelta = 180
	}
	return Bounds{
		MinLatitude:  math.Max(MinLatitude, center.Latitude-latDelta),
		MaxLatitude:  math.Min(MaxLatitude, center.Latitude+latDelta),
		MinLongitude: math.Max(MinLongitude, center.Longitude-lngDelta),
		MaxLongitude: math.Min(MaxLongitude, center.Longitude+lngDelta),
	}
}

func (b Bounds) Expand(p Point) Bounds {
	if p.Latitude < b.MinLatitude {
		b.MinLatitude = p.Latitude
	}
	if p.Latitude > b.MaxLatitude {
		b.MaxLatitude = p.Latitude
	}
	if p.Longitude < b.MinLongitude {
		b.MinLongitude = p.Longitude
	}
	if p.Longitude > b.MaxLongitude {
		b.MaxLongitude = p.Longitude
	}
	return b
}

func (b Bounds) Center() Point {
	return Point{
		Latitude:  (b.MinLatitude + b.MaxLatitude) / 2,
		Longitude: (b.MinLongitude + b.MaxLongitude) / 2,
	}
}

func (b Bounds) Contains(p Point) bool {
	return p.Latitude >= b.MinLatitude && p.Latitude <= b.MaxLatitude &&
		p.Longitude >= b.MinLongitude && p.Longitude <= b.MaxLongitude
}
