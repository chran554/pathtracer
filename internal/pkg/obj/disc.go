package obj

import (
	"math"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

// NewDiscFacetStructure returns a flat triangle fan with a shared center vertex.
// origin is the center of the disc in scene coordinates.
// normal is the nonzero direction faced by the triangles.
// radius is the positive distance from the center to each rim vertex.
// subDivisions is the number of triangles and must be at least three.
func NewDiscFacetStructure(origin, normal *vec3.T, radius float64, subDivisions int) *scene.FacetStructure {
	if subDivisions < 3 || radius <= 0 || normal.IsZero() {
		panic("a disc requires at least three subdivisions, a positive radius, and a nonzero normal")
	}

	// Choose an axis away from the normal to build a stable in-plane basis.
	unitNormal := normal.Normalized()
	axis := &vec3.UnitX
	if math.Abs(unitNormal[0]) > 0.9 {
		axis = &vec3.UnitY
	}
	u := vec3.Cross(axis, &unitNormal)
	u.Normalize()
	v := vec3.Cross(&unitNormal, &u)

	center := *origin
	rim := make([]vec3.T, subDivisions)
	for i := range rim {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(subDivisions))
		for axis := range center {
			rim[i][axis] = center[axis] + radius*(cos*u[axis]+sin*v[axis])
		}
	}

	disc := &scene.FacetStructure{Facets: make([]*scene.Facet, subDivisions)}
	for i := range rim {
		facet := &scene.Facet{Vertices: []*vec3.T{&center, &rim[i], &rim[(i+1)%subDivisions]}}
		facet.UpdateNormal()
		disc.Facets[i] = facet
	}
	disc.UpdateBounds()
	return disc
}
