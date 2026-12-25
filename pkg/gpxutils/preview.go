package gpxutils

import (
	"bytes"
	"image/color"

	"github.com/fogleman/gg"
)

const (
	PreviewWidth   = 1200
	PreviewHeight  = 800
	previewPadding = 60.0
)

type PreviewPalette struct {
	Background color.Color
	Route      color.Color
	Start      color.Color
	Finish     color.Color
}

var LightPalette = PreviewPalette{
	Background: color.RGBA{R: 250, G: 250, B: 250, A: 255},
	Route:      color.RGBA{R: 30, G: 107, B: 196, A: 255},
	Start:      color.RGBA{R: 46, G: 160, B: 67, A: 255},
	Finish:     color.RGBA{R: 203, G: 56, B: 56, A: 255},
}

var DarkPalette = PreviewPalette{
	Background: color.RGBA{R: 24, G: 26, B: 31, A: 255},
	Route:      color.RGBA{R: 96, G: 165, B: 250, A: 255},
	Start:      color.RGBA{R: 80, G: 200, B: 120, A: 255},
	Finish:     color.RGBA{R: 248, G: 113, B: 113, A: 255},
}

func RenderPreview(route *Route, width, height int, palette PreviewPalette) ([]byte, error) {
	if route == nil || len(route.Points) == 0 {
		return nil, ErrNoPoints
	}
	if width <= 0 || height <= 0 {
		return nil, ErrInvalidPreviewSize
	}
	dc := gg.NewContext(width, height)
	dc.SetColor(palette.Background)
	dc.Clear()

	project := projector(route.Bounds, float64(width), float64(height))

	dc.SetLineWidth(4)
	dc.SetLineCapRound()
	dc.SetLineJoinRound()
	dc.SetColor(palette.Route)
	for i, p := range route.Points {
		x, y := project(p)
		if i == 0 {
			dc.MoveTo(x, y)
			continue
		}
		dc.LineTo(x, y)
	}
	dc.Stroke()

	startX, startY := project(route.Points[0])
	dc.SetColor(palette.Start)
	dc.DrawCircle(startX, startY, 8)
	dc.Fill()

	endX, endY := project(route.Points[len(route.Points)-1])
	dc.SetColor(palette.Finish)
	dc.DrawCircle(endX, endY, 8)
	dc.Fill()

	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func projector(bounds Bounds, width, height float64) func(Point) (float64, float64) {
	latSpan := bounds.MaxLatitude - bounds.MinLatitude
	lngSpan := bounds.MaxLongitude - bounds.MinLongitude
	if latSpan <= 0 {
		latSpan = 1e-6
	}
	if lngSpan <= 0 {
		lngSpan = 1e-6
	}
	availW := width - 2*previewPadding
	availH := height - 2*previewPadding
	scale := minFloat(availW/lngSpan, availH/latSpan)

	centerLat := (bounds.MinLatitude + bounds.MaxLatitude) / 2
	centerLng := (bounds.MinLongitude + bounds.MaxLongitude) / 2
	offsetX := width/2 - centerLng*scale
	offsetY := height/2 + centerLat*scale

	return func(p Point) (float64, float64) {
		return p.Longitude*scale + offsetX, offsetY - p.Latitude*scale
	}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
