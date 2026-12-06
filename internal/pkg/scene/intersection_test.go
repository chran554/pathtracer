package scene

import (
	"fmt"
	"math"
	"testing"

	"github.com/ungerik/go3d/float64/vec3"
)

// TestFacetIntersectionSharedEdge checks that adjacent triangles include their common boundary from either side.
func TestFacetIntersectionSharedEdge(t *testing.T) {
	// Arrange
	// Squaring span requires rounding, so a fused edge calculation can misclassify the midpoint.
	const span = 1<<27 + 1
	const offset = 0x1p-24 // Two units in the last place at either endpoint.
	a, b := &vec3.T{-span, -span, 0}, &vec3.T{span, span, 0}
	left := &Facet{Vertices: []*vec3.T{a, b, {-span, span, 0}}}
	right := &Facet{Vertices: []*vec3.T{b, a, {span, -span, 0}}}
	left.UpdateNormal()
	right.UpdateNormal()

	for _, tt := range []struct {
		name              string
		target            vec3.T
		leftHit, rightHit bool
	}{
		{"midpoint", vec3.T{}, true, true},
		{"vertex A", *a, true, true},
		{"vertex B", *b, true, true},
		{"just left", vec3.T{0, offset, 0}, true, false},
		{"just right", vec3.T{0, -offset, 0}, false, true},
	} {
		// 15/22 is inexact: dividing to form the shear would move an on-ray vertex off the boundary.
		for _, heading := range []vec3.T{{0.25, 0.125, -1}, {-0.25, -0.125, 1}, {15, 0, 22}, {-15, 0, -22}} {
			t.Run(fmt.Sprintf("%s/dz=%g", tt.name, heading[2]), func(t *testing.T) {
				origin := vec3.Sub(&tt.target, &heading)
				ray := &Ray{Origin: &origin, Heading: &heading}

				// Act
				leftHit, _, _, _ := FacetIntersection2(ray, left)
				rightHit, _, _, _ := FacetIntersection2(ray, right)

				// Assert
				if leftHit != tt.leftHit || rightHit != tt.rightHit {
					t.Fatalf("left and right hits = (%t, %t), want (%t, %t)", leftHit, rightHit, tt.leftHit, tt.rightHit)
				}
			})
		}
	}
}

// TestFacetIntersectionWeights checks hit position and vertex order across ray axes and facet windings.
func TestFacetIntersectionWeights(t *testing.T) {
	for _, heading := range []vec3.T{{4, 1, -2}, {1, -4, 2}, {-1, 2, 4}} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/reverse=%t", heading, reverse), func(t *testing.T) {
				// Arrange
				facet := &Facet{Vertices: []*vec3.T{{0, 0, 2}, {8, 0, 2}, {0, 8, 2}}}
				target := vec3.T{2, 5, 2}
				want := vec3.T{0.125, 0.25, 0.625}
				if reverse {
					facet.ChangeWindingOrder()
					want[0], want[2] = want[2], want[0]
				}
				facet.UpdateNormal()
				origin := vec3.Sub(&target, &heading)

				// Act
				hit, point, normal, weights := FacetIntersection2(&Ray{&origin, &heading}, facet)

				// Assert
				if !hit || *point != target || *weights != want || *normal != *facet.Normal {
					t.Fatalf("hit %t, point %v, normal %v, weights %v; want %v, %v, %v", hit, point, normal, weights, target, facet.Normal, want)
				}
			})
		}
	}
}

// TestFacetIntersectionLimits checks ray endpoints, singular projections and thin triangles.
func TestFacetIntersectionLimits(t *testing.T) {
	// Arrange
	unit := []*vec3.T{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}}
	const long = 1 << 27
	for _, tt := range []struct {
		name            string
		vertices        []*vec3.T
		origin, heading vec3.T
		wantPoint       *vec3.T
	}{
		{"origin on facet", unit, vec3.T{0.25, 0.5, 0}, vec3.T{1, 2, 3}, &vec3.T{0.25, 0.5, 0}},
		{"origin on tilted facet", []*vec3.T{{66, 27, 47}, {82, 51, 87}, {122, -5, 55}}, vec3.T{105, 13, 62}, vec3.T{4, 9, 6}, &vec3.T{105, 13, 62}},
		{"behind ray", unit, vec3.T{0.25, 0.5, 1}, vec3.T{0, 0, 1}, nil},
		{"behind ray rounds to negative zero", unit, vec3.T{0.25, 0.5, math.SmallestNonzeroFloat64}, vec3.T{0, 0, 2}, nil},
		{"parallel", unit, vec3.T{0.25, 0.5, 1}, vec3.T{1, 0, 0}, nil},
		{"zero heading", unit, vec3.T{}, vec3.T{}, nil},
		{"repeated vertex", []*vec3.T{unit[0], unit[1], unit[1]}, vec3.T{0.25, 0, 1}, vec3.T{0, 0, -1}, nil},
		{"collinear", []*vec3.T{{-1, -2, -7}, {}, {2, 4, 14}}, vec3.T{-2, -8, -11}, vec3.T{2, 8, 11}, nil},
		// Here rounding in the projection gives collinear vertices a nonzero projected area.
		{"collinear after rounding", []*vec3.T{{-3, -9, -4}, {}, {6, 18, 8}}, vec3.T{-110635095, -108091819, -133027075}, vec3.T{110635095, 108091819, 133027075}, nil},
		{"coplanar", []*vec3.T{{-1, -2, -7}, {}, {3, 10, 18}}, vec3.T{-2, -8, -11}, vec3.T{2, 8, 11}, nil},
		{"thin triangle", []*vec3.T{{}, {1, 1, 0}, {1, 1 + 0x1p-35, 0}}, vec3.T{0.5, 0.5 + 0x1p-37, 1}, vec3.T{0, 0, -1}, &vec3.T{0.5, 0.5 + 0x1p-37, 0}},
		// The long sides enclose half a square unit, but both products in the cross product round to the same float.
		{"rounded products", []*vec3.T{{}, {long, long + 1, 0}, {long + 1, long + 2, 0}}, vec3.T{0, 0, 1}, vec3.T{0, 0, -1}, &vec3.T{}},
		{"subnormal area", []*vec3.T{{}, {0x1p-512, 0, 0}, {0, 0x1p-512, 0}}, vec3.T{0, 0, 1}, vec3.T{0, 0, -1}, &vec3.T{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			facet := &Facet{Vertices: tt.vertices}
			facet.UpdateNormal()

			// Act
			hit, point, normal, weights := FacetIntersection2(&Ray{&tt.origin, &tt.heading}, facet)

			// Assert
			if tt.wantPoint == nil {
				if hit || point != nil || normal != nil || weights != nil {
					t.Fatalf("want miss, got hit %t, point %v, normal %v and weights %v", hit, point, normal, weights)
				}
				return
			}
			if !hit || *point != *tt.wantPoint {
				t.Fatalf("hit %t at %v, want hit at %v", hit, point, tt.wantPoint)
			}
			if sum := weights[0] + weights[1] + weights[2]; !(math.Abs(sum-1) < 1e-14) {
				t.Fatalf("weights %v sum to %g, want 1", weights, sum)
			}
		})
	}
}
