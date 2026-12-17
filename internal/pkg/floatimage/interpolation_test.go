package floatimage

import (
	"math"
	"pathtracer/internal/pkg/color"
	"testing"

	"os"
	"path/filepath"

	"github.com/stretchr/testify/assert"
)

// TestNormalizedNearestNeighbor verifies equal texel extents; the last row and column previously required a coordinate of exactly one.
func TestNormalizedNearestNeighbor(t *testing.T) {
	// Arrange
	const width, height = 8, 4
	src := NewFloatImage("texel grid", width, height)
	for y := range height {
		for x := range width {
			src.SetPixel(x, y, color.NewColor(float64(x)/width, float64(y)/height, 0))
		}
	}

	for y := range height {
		for x := range width {
			// Act
			left, top := float64(x)/width, float64(y)/height
			right := math.Nextafter(float64(x+1)/width, 0)
			bottom := math.Nextafter(float64(y+1)/height, 0)
			first := src.GetInterpolatedPixelByNormalizedCoordinates(left, top, InterpolationNearestNeighbor)
			last := src.GetInterpolatedPixelByNormalizedCoordinates(right, bottom, InterpolationNearestNeighbor)

			// Assert
			want := src.GetPixel(x, y)
			if *first != *want || *last != *want {
				t.Fatalf("texel (%d,%d): got %v and %v at opposite corners, want %v", x, y, first, last, want)
			}
		}
	}
	assert.Equal(t, src.GetPixel(width-1, height-1), src.GetInterpolatedPixelByNormalizedCoordinates(1, 1, InterpolationNearestNeighbor))
}

func TestInterpolation_Save(t *testing.T) {
	// 1. Create a 5x5 test image with linear color values.
	// Interpolation should be performed in linear space for physically correct results.
	// The WriteImage function will handle gamma encoding when saving the final image.
	srcSize := 5
	src := NewFloatImage("source", srcSize, srcSize)
	for y := range srcSize {
		for x := range srcSize {
			// Create a simple pattern
			r := float64(x) / float64(srcSize-1)
			g := float64(y) / float64(srcSize-1)
			b := 1.0 - (r+g)/2.0
			src.SetPixel(x, y, color.NewColor(r, g, b))
		}
	}
	// Add a dot in the middle
	src.SetPixel(2, 2, color.NewColor(1, 1, 1))

	dstSize := 50
	tesCases := []struct {
		name          string
		interpolation Interpolation
		sampleOffset  float64
		file          string
	}{
		{"NearestNeighbor", InterpolationNearestNeighbor, 0.0, "interpolation_nearest.png"},
		{"Bilinear", InterpolationBilinear, -0.5, "interpolation_bilinear.png"},
		{"Bicubic", InterpolationBicubic, -0.5, "interpolation_bicubic.png"},
	}

	renderDir := "../../../rendered"
	_ = os.MkdirAll(renderDir, 0755)

	for _, testCase := range tesCases {
		t.Run(testCase.name, func(t *testing.T) {
			dst := NewFloatImage(testCase.name, dstSize, dstSize)
			scale := float64(srcSize+1) / float64(dstSize-1)

			for y := range dstSize {
				// fmt.Printf("pos: %0.3f\n", float64(y)*scale-0.5)

				for x := range dstSize {
					srcX := float64(x)*scale - 0.5
					srcY := float64(y)*scale - 0.5
					srcX += testCase.sampleOffset
					srcY += testCase.sampleOffset

					c := src.GetInterpolatedPixel(srcX, srcY, testCase.interpolation)
					dst.SetPixel(x, y, c)
				}
			}

			outputPath := filepath.Join(renderDir, testCase.file)
			WritePngImage(outputPath, dst)

			_, err := os.Stat(outputPath)
			assert.NoError(t, err, "Output file should exist: %s", outputPath)
		})
	}
}

func TestInterpolation(t *testing.T) {
	fi := NewFloatImage("test", 4, 4)
	// Fill with some pattern
	for y := range 4 {
		for x := range 4 {
			fi.SetPixel(x, y, color.NewColor(float64(x)/3.0, float64(y)/3.0, 0))
		}
	}

	t.Run("Bilinear", func(t *testing.T) {
		c := fi.GetInterpolatedPixel(1.5, 1.5, InterpolationBilinear)
		assert.InDelta(t, 0.5, c.R, 0.001)
		assert.InDelta(t, 0.5, c.G, 0.001)
	})

	t.Run("Bicubic", func(t *testing.T) {
		c := fi.GetInterpolatedPixel(1.5, 1.5, InterpolationBicubic)
		// For a linear gradient, bicubic should also return the midpoint if it behaves well
		assert.InDelta(t, 0.5, c.R, 0.001)
		assert.InDelta(t, 0.5, c.G, 0.001)
	})

	t.Run("BicubicBoundary", func(t *testing.T) {
		// Test near boundary to ensure no panic and reasonable values
		c := fi.GetInterpolatedPixel(0.1, 0.1, InterpolationBicubic)
		assert.NotNil(t, c)

		// Test near boundary to ensure no panic and reasonable values
		c = fi.GetInterpolatedPixel(0.0, 0.0, InterpolationBicubic)
		assert.NotNil(t, c)

		// Test near boundary to ensure no panic and reasonable values
		c = fi.GetInterpolatedPixel(float64(fi.Bounds().Dx()-1), float64(fi.Bounds().Dy()-1), InterpolationBicubic)
		assert.NotNil(t, c)

		// Test near boundary to ensure no panic and reasonable values
		c = fi.GetInterpolatedPixel(float64(fi.Bounds().Dx()), float64(fi.Bounds().Dy()), InterpolationBicubic)
		assert.NotNil(t, c)
	})
}
