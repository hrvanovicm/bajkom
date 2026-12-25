package gpxutils

import (
	"errors"
	"io"
	"math"
	"strings"

	"github.com/tkrajina/gpxgo/gpx"
)

const MaxSimplifiedPoints = 800

var ErrEmptyGPX = errors.New("gpx contains no track points")
var ErrInvalidPreviewSize = errors.New("preview width and height must be positive")
var ErrNoPoints = errors.New("no points to render")

type Point struct {
	Latitude        float64
	Longitude       float64
	ElevationMeters *float64
}

type Bounds struct {
	MinLatitude  float64
	MinLongitude float64
	MaxLatitude  float64
	MaxLongitude float64
}

type Stats struct {
	DistanceMeters      float64
	ElevationGainMeters float64
	ElevationLossMeters float64
	MinElevationMeters  *float64
	MaxElevationMeters  *float64
	PointCount          int
}

type Route struct {
	Points []Point
	Bounds Bounds
	Stats  Stats
}

func Parse(r io.Reader) (*Route, error) {
	if r == nil {
		return nil, ErrEmptyGPX
	}
	parsed, err := gpx.Parse(r)
	if err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, ErrEmptyGPX
	}
	if parsed.GetTrackPointsNo() == 0 {
		parsed.ReduceGpxToSingleTrack()
	}
	return buildRoute(parsed)
}

func ParseBytes(data []byte) (*Route, error) {
	if len(data) == 0 {
		return nil, ErrEmptyGPX
	}
	parsed, err := gpx.ParseBytes(data)
	if err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, ErrEmptyGPX
	}
	return buildRoute(parsed)
}

func ParseString(content string) (*Route, error) {
	if strings.TrimSpace(content) == "" {
		return nil, ErrEmptyGPX
	}
	parsed, err := gpx.ParseString(content)
	if err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, ErrEmptyGPX
	}
	return buildRoute(parsed)
}

func buildRoute(parsed *gpx.GPX) (*Route, error) {
	totalPoints := parsed.GetTrackPointsNo()
	if totalPoints == 0 {
		totalPoints = countRouteAndWaypoints(parsed)
	}
	if totalPoints == 0 {
		return nil, ErrEmptyGPX
	}

	stats := computeStats(parsed)
	bounds := computeBounds(parsed)

	if totalPoints > MaxSimplifiedPoints {
		parsed.ReduceTrackPoints(MaxSimplifiedPoints, 0)
	}

	var points []Point
	parsed.ExecuteOnTrackPoints(func(p *gpx.GPXPoint) {
		points = append(points, toPoint(p))
	})
	if len(points) == 0 {
		parsed.ExecuteOnRoutePoints(func(p *gpx.GPXPoint) {
			points = append(points, toPoint(p))
		})
	}
	if len(points) == 0 {
		parsed.ExecuteOnWaypoints(func(p *gpx.GPXPoint) {
			points = append(points, toPoint(p))
		})
	}
	if len(points) == 0 {
		return nil, ErrEmptyGPX
	}

	stats.PointCount = len(points)
	return &Route{Points: points, Bounds: bounds, Stats: stats}, nil
}

func toPoint(p *gpx.GPXPoint) Point {
	pt := Point{Latitude: p.Latitude, Longitude: p.Longitude}
	if p.Elevation.NotNull() {
		v := p.Elevation.Value()
		pt.ElevationMeters = &v
	}
	return pt
}

func computeStats(parsed *gpx.GPX) Stats {
	stats := Stats{DistanceMeters: parsed.Length3D()}
	updown := parsed.UphillDownhill()
	stats.ElevationGainMeters = updown.Uphill
	stats.ElevationLossMeters = updown.Downhill

	var minEl, maxEl float64
	var seen bool
	parsed.ExecuteOnTrackPoints(func(p *gpx.GPXPoint) {
		if !p.Elevation.NotNull() {
			return
		}
		v := p.Elevation.Value()
		if !seen {
			minEl, maxEl, seen = v, v, true
			return
		}
		if v < minEl {
			minEl = v
		}
		if v > maxEl {
			maxEl = v
		}
	})
	if seen {
		stats.MinElevationMeters = &minEl
		stats.MaxElevationMeters = &maxEl
	}
	return stats
}

func computeBounds(parsed *gpx.GPX) Bounds {
	b := parsed.Bounds()
	if isZeroBounds(b) {
		var bounds Bounds
		var seen bool
		parsed.ExecuteOnTrackPoints(func(p *gpx.GPXPoint) {
			if !seen {
				bounds = Bounds{
					MinLatitude:  p.Latitude,
					MaxLatitude:  p.Latitude,
					MinLongitude: p.Longitude,
					MaxLongitude: p.Longitude,
				}
				seen = true
				return
			}
			bounds.MinLatitude = math.Min(bounds.MinLatitude, p.Latitude)
			bounds.MaxLatitude = math.Max(bounds.MaxLatitude, p.Latitude)
			bounds.MinLongitude = math.Min(bounds.MinLongitude, p.Longitude)
			bounds.MaxLongitude = math.Max(bounds.MaxLongitude, p.Longitude)
		})
		if seen {
			return bounds
		}
		parsed.ExecuteOnRoutePoints(func(p *gpx.GPXPoint) {
			if !seen {
				bounds = Bounds{
					MinLatitude:  p.Latitude,
					MaxLatitude:  p.Latitude,
					MinLongitude: p.Longitude,
					MaxLongitude: p.Longitude,
				}
				seen = true
				return
			}
			bounds.MinLatitude = math.Min(bounds.MinLatitude, p.Latitude)
			bounds.MaxLatitude = math.Max(bounds.MaxLatitude, p.Latitude)
			bounds.MinLongitude = math.Min(bounds.MinLongitude, p.Longitude)
			bounds.MaxLongitude = math.Max(bounds.MaxLongitude, p.Longitude)
		})
		return bounds
	}
	return Bounds{
		MinLatitude:  b.MinLatitude,
		MinLongitude: b.MinLongitude,
		MaxLatitude:  b.MaxLatitude,
		MaxLongitude: b.MaxLongitude,
	}
}

func isZeroBounds(b gpx.GpxBounds) bool {
	return b.MinLatitude == 0 && b.MaxLatitude == 0 && b.MinLongitude == 0 && b.MaxLongitude == 0
}

func countRouteAndWaypoints(parsed *gpx.GPX) int {
	total := 0
	for i := range parsed.Routes {
		total += len(parsed.Routes[i].Points)
	}
	total += len(parsed.Waypoints)
	return total
}
