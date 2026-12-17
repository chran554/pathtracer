package floatimage

import (
	"math"
	"pathtracer/internal/pkg/color"
)

type Interpolation string

const (
	InterpolationNearestNeighbor = "nearest neighbour" // InterpolationNearestNeighbor selects the texel containing the sample point.
	InterpolationBilinear        = "bilinear"          // InterpolationBilinear blends a 2×2 texel neighborhood linearly along each axis.
	InterpolationBicubic         = "bicubic"           // InterpolationBicubic blends a 4×4 texel neighborhood using Catmull-Rom weights.
)

// GetInterpolatedPixelByNormalizedCoordinates samples the image at normalized coordinates.
// srcX is the horizontal position in [0, 1], from the first column to the last.
// srcY is the vertical position in [0, 1], from the first row to the last.
// interpolation selects [InterpolationNearestNeighbor], [InterpolationBilinear], or [InterpolationBicubic].
// Unrecognized values use nearest-neighbor sampling.
// The result is the sampled RGBA color.
func (fi *FloatImage) GetInterpolatedPixelByNormalizedCoordinates(srcX, srcY float64, interpolation Interpolation) *color.Color {
	// Nearest-neighbor sampling divides each axis into one equal interval per texel.
	scaleX, scaleY := fi.Width, fi.Height
	if interpolation == InterpolationBilinear || interpolation == InterpolationBicubic {
		// The interpolation kernels map the endpoints to the first and last texel centers.
		scaleX--
		scaleY--
	}
	return fi.GetInterpolatedPixel(srcX*float64(scaleX), srcY*float64(scaleY), interpolation)
}

// GetInterpolatedPixel samples the image in pixel coordinates, clamping texel indices at the edges.
// srcX is the column position in pixels, in [0, Width) for nearest neighbor or [0, Width-1] between texel centers.
// srcY is the row position in pixels, in [0, Height) for nearest neighbor or [0, Height-1] between texel centers.
// interpolation selects [InterpolationNearestNeighbor], [InterpolationBilinear], or [InterpolationBicubic].
// Unrecognized values use nearest-neighbor sampling, which discards the fractional parts.
// The result is the sampled RGBA color.
func (fi *FloatImage) GetInterpolatedPixel(srcX, srcY float64, interpolation Interpolation) *color.Color {
	switch interpolation {
	case InterpolationBilinear:
		return fi.GetBilinearInterpolatedPixel(srcX, srcY)
	case InterpolationBicubic:
		return fi.GetBicubicInterpolatedPixel(srcX, srcY)
	case InterpolationNearestNeighbor:
		fallthrough
	default:
		x := clampInt(int(srcX), fi.Bounds().Min.X, fi.Bounds().Max.X-1)
		y := clampInt(int(srcY), fi.Bounds().Min.Y, fi.Bounds().Max.Y-1)
		pixel := *fi.GetPixel(x, y)
		return &pixel
	}
}

// GetBilinearInterpolatedPixel samples a 2×2 texel neighborhood using linear weights along each axis.
// srcX is the horizontal position in pixels, spanning [0, Width-1] from first to last texel center.
// srcY is the vertical position in pixels, spanning [0, Height-1] from first to last texel center.
// Samples beyond the image use the nearest edge texel for each out-of-bounds index.
// The result is the bilinearly interpolated RGBA color.
func (fi *FloatImage) GetBilinearInterpolatedPixel(srcX, srcY float64) *color.Color {
	x0, y0 := int(math.Floor(srcX)), int(math.Floor(srcY))
	x1, y1 := x0+1, y0+1

	// Ensure coordinates stay within image bounds
	bounds := fi.Bounds()
	x0 = clampInt(x0, bounds.Min.X, bounds.Max.X-1)
	y0 = clampInt(y0, bounds.Min.Y, bounds.Max.Y-1)
	x1 = clampInt(x1, bounds.Min.X, bounds.Max.X-1)
	y1 = clampInt(y1, bounds.Min.Y, bounds.Max.Y-1)

	// Calculate fractional weights
	fx := float32(srcX) - float32(x0)
	fy := float32(srcY) - float32(y0)
	fx1, fy1 := 1-fx, 1-fy

	// Fetch the color values from neighboring pixels
	c00 := fi.GetPixel(x0, y0)
	c10 := fi.GetPixel(x1, y0)
	c01 := fi.GetPixel(x0, y1)
	c11 := fi.GetPixel(x1, y1)

	// Compute the weighted sum of the RGB channels
	r := fx1*fy1*c00.R +
		fx*fy1*c10.R +
		fx1*fy*c01.R +
		fx*fy*c11.R

	g := fx1*fy1*c00.G +
		fx*fy1*c10.G +
		fx1*fy*c01.G +
		fx*fy*c11.G

	b := fx1*fy1*c00.B +
		fx*fy1*c10.B +
		fx1*fy*c01.B +
		fx*fy*c11.B

	a := fx1*fy1*c00.A +
		fx*fy1*c10.A +
		fx1*fy*c01.A +
		fx*fy*c11.A

	// Return the interpolated color
	return &color.Color{R: r, G: g, B: b, A: a}
}

// GetBicubicInterpolatedPixel samples a 4×4 texel neighborhood using Catmull-Rom weights along each axis.
// srcX is the horizontal position in pixels, spanning [0, Width-1] from first to last texel center.
// srcY is the vertical position in pixels, spanning [0, Height-1] from first to last texel center.
// Out-of-bounds neighborhood indices are clamped to the image edges.
// The result is the bicubically interpolated RGBA color.
func (fi *FloatImage) GetBicubicInterpolatedPixel(srcX, srcY float64) *color.Color {
	x0 := int(math.Floor(srcX))
	y0 := int(math.Floor(srcY))

	// Fractional part
	tx := srcX - float64(x0)
	ty := srcY - float64(y0)

	// Cubic weights
	wx := cubicWeights(tx)
	wy := cubicWeights(ty)

	var interpolatedR, interpolatedG, interpolatedB, interpolatedA float32

	bounds := fi.Bounds()

	for offsetY := -1; offsetY <= 2; offsetY++ {
		y := clampInt(y0+offsetY, bounds.Min.Y, bounds.Max.Y-1)
		rowWeight := float32(wy[offsetY+1])

		for offsetX := -1; offsetX <= 2; offsetX++ {
			x := clampInt(x0+offsetX, bounds.Min.X, bounds.Max.X-1)
			pixelWeight := rowWeight * float32(wx[offsetX+1])

			c := fi.GetPixel(x, y)
			interpolatedR += c.R * pixelWeight
			interpolatedG += c.G * pixelWeight
			interpolatedB += c.B * pixelWeight
			interpolatedA += c.A * pixelWeight
		}
	}

	return &color.Color{R: interpolatedR, G: interpolatedG, B: interpolatedB, A: interpolatedA}
}

// cubicWeights computes uniform Catmull-Rom interpolation weights along one texel axis.
// t is the fractional offset in [0, 1) from texel i toward texel i+1.
// The returned weights apply to texels i-1, i, i+1, and i+2, in that order.
// See the basis matrix in [Uniform Catmull–Rom Splines].
//
// [Uniform Catmull–Rom Splines]: https://splines.readthedocs.io/en/0.3.0/euclidean/catmull-rom-uniform.html
func cubicWeights(t float64) [4]float64 {
	t2 := t * t
	t3 := t2 * t
	return [4]float64{
		0.5 * (-t3 + 2*t2 - t),
		0.5 * (3*t3 - 5*t2 + 2),
		0.5 * (-3*t3 + 4*t2 + t),
		0.5 * (t3 - t2),
	}
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
