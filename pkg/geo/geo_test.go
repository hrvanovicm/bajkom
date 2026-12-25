package geo

import (
	"math"
	"testing"
)

func TestValidatePoint(t *testing.T) {
	if err := ValidatePoint(43.85, 18.41); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidatePoint(91, 18.41); err == nil {
		t.Fatal("expected latitude error")
	}
	if err := ValidatePoint(43.85, 181); err == nil {
		t.Fatal("expected longitude error")
	}
}

func TestGeoJSONRoundTrip(t *testing.T) {
	p := Point{Latitude: 43.85, Longitude: 18.41}
	gj := ToGeoJSONPoint(p)
	if gj.Type != "Point" || len(gj.Coordinates) != 2 {
		t.Fatalf("unexpected geojson: %+v", gj)
	}
	if gj.Coordinates[0] != p.Longitude || gj.Coordinates[1] != p.Latitude {
		t.Fatalf("expected [lng, lat], got %v", gj.Coordinates)
	}
	got, err := FromGeoJSONPoint(gj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != p {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestHaversineDistance(t *testing.T) {
	sarajevo := Point{Latitude: 43.8563, Longitude: 18.4131}
	mostar := Point{Latitude: 43.3438, Longitude: 17.8078}
	d := DistanceKm(sarajevo, mostar)
	if d < 70 || d > 90 {
		t.Fatalf("unexpected distance: %f", d)
	}
}

func TestWithinRadiusAndBounds(t *testing.T) {
	center := Point{Latitude: 43.8563, Longitude: 18.4131}
	near := Point{Latitude: 43.86, Longitude: 18.42}
	if !WithinRadius(center, near, 20) {
		t.Fatal("expected near point inside radius")
	}
	if WithinRadius(center, near, 0) {
		t.Fatal("radius <= 0 must be false")
	}
	b := BoundingBox(center, 20)
	if !b.Contains(center) || !b.Contains(near) {
		t.Fatalf("bounds should contain points: %+v", b)
	}
	c := b.Center()
	if math.Abs(c.Latitude-center.Latitude) > 1e-6 || math.Abs(c.Longitude-center.Longitude) > 1e-6 {
		t.Fatalf("unexpected center: %+v", c)
	}
}
