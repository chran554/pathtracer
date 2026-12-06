package obj

import (
	"pathtracer/internal/pkg/floatimage"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec2"
	"github.com/ungerik/go3d/float64/vec3"
)

type SquareType int

const (
	SquareTypeXYPlane SquareType = iota // Square lower left corner is located at (0,0,0) on axes. Each side is 1 unit in length from [0, 1]. Normal parallel to z-axis.
	SquareTypeYZPlane                   // Square lower left corner is located at (0,0,0) on axes. Each side is 1 unit in length from [0, 1]. Normal parallel to x-axis.
	SquareTypeXZPlane                   // Square lower left corner is located at (0,0,0) on axes. Each side is 1 unit in length from [0, 1]. Normal anti-parallel to y-axis (parallel to inverted direction of y-axis).
)

// NewSquareFacetStructure returns a facet structure containing a square with one-unit sides.
// squareType selects the XY, YZ, or XZ coordinate plane.
// texture is the albedo image mapped across the square, or nil for an untextured square.
// centerOnOrigin places the center at the origin when true, spanning -0.5 to 0.5
// along both in-plane axes. When false, one corner is at the origin and both axes span 0 to 1.
func NewSquareFacetStructure(squareType SquareType, texture *floatimage.FloatImage, centerOnOrigin bool) *scene.FacetStructure {
	fs := &scene.FacetStructure{Facets: NewSquare(squareType, texture)}
	fs.UpdateBounds()
	if centerOnOrigin {
		fs.Translate(fs.Bounds.Center().Scale(-1.0))
	}
	return fs
}

// NewSquare returns two triangular facets forming a square with one-unit sides.
// squareType selects the XY, YZ, or XZ coordinate plane. One corner is at the
// origin, and the square spans 0 to 1 along both in-plane axes.
// texture is the albedo image mapped across the square, or nil for an untextured square.
func NewSquare(squareType SquareType, texture *floatimage.FloatImage) []*scene.Facet {
	p1 := vec3.T{1, 1, 0} // Top right close            3----------2
	// p2 := vec3.T{1, 1, 1} // Top right away         /          /|         y
	p3 := vec3.T{0, 1, 1} // Top left away            /          / |         ^
	p4 := vec3.T{0, 1, 0} // Top left close          4----------1  |         |   z
	p5 := vec3.T{1, 0, 0} // Bottom right close      | (7)      |  6         |  7
	p6 := vec3.T{1, 0, 1} // Bottom right away       |          | /          | /
	p7 := vec3.T{0, 0, 1} // Bottom left away        |          |/           |/
	p8 := vec3.T{0, 0, 0} // Bottom left close       8----------5            *----> x

	switch squareType {
	case SquareTypeXYPlane:
		return getSquareFacets(&p8, &p5, &p1, &p4, texture)
	case SquareTypeYZPlane:
		return getSquareFacets(&p8, &p7, &p3, &p4, texture)
	case SquareTypeXZPlane:
		fallthrough
	default:
		return getSquareFacets(&p8, &p5, &p6, &p7, texture)
	}
}

// getSquareFacets creates a "four-corner facet" using four points (p1,p2,p3,p4).
// The result is two triangles side by side (p1,p2,p4) and (p4,p2,p3).
// Normal direction is calculated as pointing towards the observer if the points are listed in counter-clockwise order.
// No test nor calculation is made that the points are exactly on the same plane.
func getSquareFacets(p1, p2, p3, p4 *vec3.T, texture *floatimage.FloatImage) []*scene.Facet {
	//  p4 *---* p3
	//     |\  |
	//     | \ |
	//     |  \|
	//  p1 *---* p2
	//
	// (Normal calculated for each sub-triangle and s aimed towards observer.)

	n1v1 := p2.Subed(p1)
	n1v2 := p4.Subed(p1)
	normal1 := vec3.Cross(&n1v1, &n1v2)
	normal1.Normalize()

	n2v1 := p4.Subed(p3)
	n2v2 := p2.Subed(p3)
	normal2 := vec3.Cross(&n2v1, &n2v2)
	normal2.Normalize()

	facet1 := scene.Facet{Vertices: []*vec3.T{p1, p2, p4}, Normal: &normal1}
	facet2 := scene.Facet{Vertices: []*vec3.T{p4, p2, p3}, Normal: &normal2}

	if texture != nil {
		t := &scene.Texture{Type: scene.TextureTypeAlbedo, Strength: 1, Image: texture, Interpolation: floatimage.InterpolationBicubic}
		facet1.Textures = append(facet1.Textures, &scene.FacetTexture{Texture: t, Coordinates: []*vec2.T{{0.0, 0.0}, {1.0, 0.0}, {0.0, 1.0}}})
		facet2.Textures = append(facet2.Textures, &scene.FacetTexture{Texture: t, Coordinates: []*vec2.T{{0.0, 1.0}, {1.0, 0.0}, {1.0, 1.0}}})
	}

	return []*scene.Facet{&facet1, &facet2}
}
