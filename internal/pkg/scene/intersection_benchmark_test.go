package scene

import (
	"testing"

	"github.com/ungerik/go3d/float64/vec3"
)

// BenchmarkFacetIntersection measures direct triangle tests and traversal of a row of 32 facets.
func BenchmarkFacetIntersection(b *testing.B) {
	structure := &FacetStructure{}
	for i := range 32 {
		x := float64(i)
		facet := &Facet{Vertices: []*vec3.T{{x, 0, 0}, {x + 1, 0, 0}, {x, 1, 0}}}
		structure.Facets = append(structure.Facets, facet)
	}
	structure.Initialize()
	ray := &Ray{Origin: &vec3.T{15, 0, 1}, Heading: &vec3.T{0.25, 0.125, -1}}

	for _, tt := range []struct {
		name  string
		facet *Facet
		hit   bool
	}{
		{"Hit", structure.Facets[15], true},
		{"Miss", structure.Facets[16], false},
	} {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if hit, _, _, _ := FacetIntersection2(ray, tt.facet); hit != tt.hit {
					b.Fatalf("hit = %t, want %t", hit, tt.hit)
				}
			}
		})
	}

	b.Run("Traversal32", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, facet, _, _, _, _ := FacetStructureIntersection(ray, structure, nil); facet != structure.Facets[15] {
				b.Fatal("ray missed the expected facet")
			}
		}
	})
}
