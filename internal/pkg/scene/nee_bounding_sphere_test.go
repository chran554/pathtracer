package scene

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ungerik/go3d/float64/vec3"
)

// TestNEEBoundingSphereNodeTransforms verifies that each bound and shared vertex follows a parent transform exactly once.
func TestNEEBoundingSphereNodeTransforms(t *testing.T) {
	pivot := &vec3.T{1, 1, 1}
	for _, test := range []struct {
		name      string
		transform func(*SceneNode)
		center    vec3.T
		radius    float64
	}{
		{"translate", func(n *SceneNode) { n.Translate(&vec3.T{1, -2, 3}) }, vec3.T{3, 1, 7}, 2},
		{"rotate X", func(n *SceneNode) { n.RotateX(pivot, math.Pi/2) }, vec3.T{2, 4, -1}, 2},
		{"rotate Y", func(n *SceneNode) { n.RotateY(pivot, math.Pi/2) }, vec3.T{-2, 3, 2}, 2},
		{"rotate Z", func(n *SceneNode) { n.RotateZ(pivot, math.Pi/2) }, vec3.T{-1, 2, 4}, 2},
		{"scale uniformly", func(n *SceneNode) { n.Scale(pivot, &vec3.T{2, 2, 2}) }, vec3.T{3, 5, 7}, 4},
		{"scale unevenly", func(n *SceneNode) { n.Scale(pivot, &vec3.T{-3, 0.5, 2}) }, vec3.T{-2, 2, 7}, 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			nodeBound := &NEEBoundingSphere{Origin: &vec3.T{2, 3, 4}, Radius: 2}
			meshBound := &NEEBoundingSphere{Origin: &vec3.T{2, 3, 4}, Radius: 2}
			facet := &Facet{Vertices: []*vec3.T{meshBound.Origin, {0, 0, 0}, {1, 0, 0}}}
			facet.UpdateNormal()
			mesh := &FacetStructure{NEEBoundingSphere: meshBound, Facets: []*Facet{facet}}
			meshGroupBound := &NEEBoundingSphere{Origin: &vec3.T{2, 3, 4}, Radius: 2}
			meshGroup := &FacetStructure{NEEBoundingSphere: meshGroupBound, FacetStructures: []*FacetStructure{mesh}}
			node := NewSceneNode().FS(meshGroup)
			node.NEEBoundingSphere = nodeBound
			root := NewSceneNode().SN(node)
			root.NEEBoundingSphere = nodeBound

			// Act
			test.transform(root)

			// Assert
			for _, bound := range []*NEEBoundingSphere{nodeBound, meshGroupBound, meshBound} {
				require.InDeltaSlice(t, test.center[:], bound.Origin[:], 1e-12)
				require.Equal(t, test.radius, bound.Radius)
			}
		})
	}
}

// TestNEEBoundingSphereMeshTransforms verifies that arbitrary rotation and reflection preserve the radius of a nested mesh bound.
func TestNEEBoundingSphereMeshTransforms(t *testing.T) {
	// Arrange
	pivot := &vec3.T{1, 1, 1}
	bound := &NEEBoundingSphere{Origin: &vec3.T{2, 3, 4}, Radius: 2}
	root := &FacetStructure{FacetStructures: []*FacetStructure{{NEEBoundingSphere: bound}}}

	// Act
	root.RotateAxis(pivot, &vec3.T{0, 1, 0}, math.Pi/2)
	root.FlipX(pivot)

	// Assert
	require.InDeltaSlice(t, []float64{-2, 3, 0}, bound.Origin[:], 1e-12)
	require.Equal(t, 2.0, bound.Radius)
	require.True(t, root.Bounds.IsZeroBounds())
}
