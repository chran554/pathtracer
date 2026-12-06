package scene

import (
	"math"

	"github.com/ungerik/go3d/float64/vec3"
)

// NEEBoundingSphere defines a spherical region to sample for next-event estimation.
type NEEBoundingSphere struct {
	Origin *vec3.T // Origin is the sphere center in scene coordinates.
	Radius float64 // Radius is the extent in scene units. A zero radius disables sampling.
}

// translate moves the sphere center once per translation.
// translation is the displacement in scene units.
// translatedPoints tracks centers and geometry points already moved.
func (s *NEEBoundingSphere) translate(translation *vec3.T, translatedPoints map[*vec3.T]struct{}) {
	if s == nil || s.Origin == nil {
		return
	}
	if _, translated := translatedPoints[s.Origin]; !translated {
		s.Origin.Add(translation)
		translatedPoints[s.Origin] = struct{}{}
	}
}

// scale transforms the center and conservatively encloses the scaled sphere.
// pivot is the fixed point of the transformation.
// factors are the scale factors along the scene axes.
// scaledPoints tracks centers and geometry points already transformed.
// scaledBounds tracks radii already transformed within this operation.
func (s *NEEBoundingSphere) scale(pivot, factors *vec3.T, scaledPoints map[*vec3.T]struct{}, scaledBounds map[*NEEBoundingSphere]struct{}) {
	if s == nil {
		return
	}
	if _, scaled := scaledBounds[s]; scaled {
		return
	}
	scalePoint(s.Origin, pivot, factors, scaledPoints)
	s.Radius *= max(math.Abs(factors[0]), math.Abs(factors[1]), math.Abs(factors[2]))
	scaledBounds[s] = struct{}{}
}
