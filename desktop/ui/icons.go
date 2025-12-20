package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"

	"fyne.io/fyne/v2"
)

// Icon colors
var (
	enabledColor  = color.RGBA{R: 76, G: 175, B: 80, A: 255}   // Material Green 500
	disabledColor = color.RGBA{R: 158, G: 158, B: 158, A: 255} // Material Gray 500
	textColor     = color.RGBA{R: 255, G: 255, B: 255, A: 255} // White
)

// Icon resources generated at init
var (
	IconEnabled  *fyne.StaticResource
	IconDisabled *fyne.StaticResource
)

func init() {
	IconEnabled = &fyne.StaticResource{
		StaticName:    "icon_enabled.png",
		StaticContent: generateIcon(enabledColor, 64),
	}
	IconDisabled = &fyne.StaticResource{
		StaticName:    "icon_disabled.png",
		StaticContent: generateIcon(disabledColor, 64),
	}
}

// generateIcon creates a simple icon with a "W" letter on colored background
func generateIcon(bgColor color.Color, size int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Fill background with a rounded-corner effect (filled circle)
	center := float64(size) / 2
	radius := float64(size) / 2

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Calculate distance from center
			dx := float64(x) - center + 0.5
			dy := float64(y) - center + 0.5
			dist := dx*dx + dy*dy

			if dist <= radius*radius {
				img.Set(x, y, bgColor)
			} else {
				img.Set(x, y, color.Transparent)
			}
		}
	}

	// Draw a simple "W" letter in white
	drawW(img, size, textColor)

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// drawW draws a simple W letter on the icon
func drawW(img *image.RGBA, size int, c color.Color) {
	// W letter coordinates (scaled to icon size)
	// Simple W shape using vertical lines with connecting diagonals
	margin := size / 6
	top := size / 4
	bottom := size * 3 / 4
	mid := size / 2

	// Line thickness
	thick := size / 12
	if thick < 2 {
		thick = 2
	}

	// Draw W as 5 vertical strokes: | \ | / |
	// Left stroke
	drawLine(img, margin, top, margin+thick/2, bottom, thick, c)
	// Left-mid diagonal
	drawLine(img, margin+thick/2, bottom, mid, mid+thick, thick, c)
	// Mid stroke (bottom of V)
	drawLine(img, mid, mid+thick, mid, mid+thick*2, thick, c)
	// Right-mid diagonal
	drawLine(img, mid, mid+thick, size-margin-thick/2, bottom, thick, c)
	// Right stroke
	drawLine(img, size-margin-thick/2, bottom, size-margin, top, thick, c)
}

// drawLine draws a thick line between two points
func drawLine(img *image.RGBA, x1, y1, x2, y2, thickness int, c color.Color) {
	// Simple Bresenham-like line drawing with thickness
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	steps := dx
	if dy > dx {
		steps = dy
	}
	if steps == 0 {
		steps = 1
	}

	xInc := float64(x2-x1) / float64(steps)
	yInc := float64(y2-y1) / float64(steps)

	x := float64(x1)
	y := float64(y1)

	halfThick := thickness / 2
	for i := 0; i <= steps; i++ {
		// Draw a small filled circle at each point for thickness
		for ty := -halfThick; ty <= halfThick; ty++ {
			for tx := -halfThick; tx <= halfThick; tx++ {
				px := int(x) + tx
				py := int(y) + ty
				if px >= 0 && px < img.Bounds().Max.X && py >= 0 && py < img.Bounds().Max.Y {
					img.Set(px, py, c)
				}
			}
		}
		x += xInc
		y += yInc
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// GetIcon returns the appropriate icon based on enabled state
func GetIcon(enabled bool) fyne.Resource {
	if enabled {
		return IconEnabled
	}
	return IconDisabled
}
