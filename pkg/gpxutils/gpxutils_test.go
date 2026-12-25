package gpxutils

import (
	"strings"
	"testing"
)

const sampleGPX = `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Sample</name>
    <trkseg>
      <trkpt lat="43.8563" lon="18.4131"><ele>500</ele><time>2024-01-01T10:00:00Z</time></trkpt>
      <trkpt lat="43.8600" lon="18.4200"><ele>550</ele><time>2024-01-01T10:05:00Z</time></trkpt>
      <trkpt lat="43.8650" lon="18.4250"><ele>600</ele><time>2024-01-01T10:10:00Z</time></trkpt>
    </trkseg>
  </trk>
</gpx>`

func TestParseString(t *testing.T) {
	route, err := ParseString(sampleGPX)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(route.Points) != 3 {
		t.Fatalf("expected 3 points, got %d", len(route.Points))
	}
	if route.Stats.DistanceMeters <= 0 {
		t.Fatalf("expected positive distance, got %f", route.Stats.DistanceMeters)
	}
	if route.Stats.ElevationGainMeters <= 0 {
		t.Fatalf("expected positive elevation gain, got %f", route.Stats.ElevationGainMeters)
	}
	if route.Stats.MinElevationMeters == nil || *route.Stats.MinElevationMeters != 500 {
		t.Fatalf("unexpected min elevation: %v", route.Stats.MinElevationMeters)
	}
	if route.Bounds.MinLatitude >= route.Bounds.MaxLatitude {
		t.Fatalf("invalid bounds: %+v", route.Bounds)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := ParseString(strings.Repeat(" ", 3)); err == nil {
		t.Fatal("expected error for blank gpx")
	}
	if _, err := ParseBytes(nil); err == nil {
		t.Fatal("expected error for nil bytes")
	}
}

func TestRenderPreview(t *testing.T) {
	route, err := ParseString(sampleGPX)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	png, err := RenderPreview(route, 320, 240, LightPalette)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if len(png) < 8 || png[0] != 0x89 || png[1] != 'P' {
		t.Fatalf("expected PNG output, got %x", png[:min(8, len(png))])
	}
	if _, err := RenderPreview(nil, 320, 240, LightPalette); err == nil {
		t.Fatal("expected error for nil route")
	}
	if _, err := RenderPreview(route, 0, 240, LightPalette); err == nil {
		t.Fatal("expected error for zero width")
	}
}
