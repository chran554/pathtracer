package obj

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ungerik/go3d/float64/vec3"
)

// TestNewDiscFacetStructure verifies the shared center, closed regular rim, and winding.
func TestNewDiscFacetStructure(t *testing.T) {
	for _, tc := range []struct {
		name      string
		normal    vec3.T
		divisions int
	}{
		{"minimum", vec3.UnitX, 3},
		{"negative axis", vec3.T{0, -4, 0}, 7},
		{"tilted", vec3.T{2, 1, -3}, 36},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			center := vec3.T{5, -2, 3}
			const radius = 4.0
			unitNormal := tc.normal.Normalized()
			chord := 2 * radius * math.Sin(math.Pi/float64(tc.divisions))

			// Act
			disc := NewDiscFacetStructure(&center, &tc.normal, radius, tc.divisions)

			// Assert
			require.Len(t, disc.Facets, tc.divisions)
			sharedCenter := disc.Facets[0].Vertices[0]
			require.Equal(t, center, *sharedCenter)
			for i, facet := range disc.Facets {
				require.Len(t, facet.Vertices, 3)
				require.Same(t, sharedCenter, facet.Vertices[0])
				rim, next := facet.Vertices[1], facet.Vertices[2]
				require.Same(t, next, disc.Facets[(i+1)%tc.divisions].Vertices[1])
				offset := rim.Subed(sharedCenter)
				require.InDelta(t, radius, offset.Length(), 1e-12)
				require.InDelta(t, 0, vec3.Dot(&offset, &unitNormal), 1e-12)
				require.InDelta(t, chord, vec3.Distance(rim, next), 1e-12)
				require.InDelta(t, 1, vec3.Dot(facet.Normal, &unitNormal), 1e-12)
			}
		})
	}
}
