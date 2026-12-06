package renderfile

import (
	"path/filepath"
	"pathtracer/internal/pkg/scene"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ungerik/go3d/float64/vec3"
	"github.com/vmihailenco/msgpack/v5"
)

// TestNEEBoundingSphereRoundTrip verifies that each bound stays with its original owner.
func TestNEEBoundingSphereRoundTrip(t *testing.T) {
	// Arrange
	nodeBound := &scene.NEEBoundingSphere{Origin: &vec3.T{3, 5, 7}, Radius: 2.5}
	structureBound := &scene.NEEBoundingSphere{Origin: &vec3.T{-1, -3, -5}, Radius: 0}
	root := &scene.SceneNode{
		ChildNodes: []*scene.SceneNode{{NEEBoundingSphere: nodeBound}},
		FacetStructures: []*scene.FacetStructure{{
			FacetStructures: []*scene.FacetStructure{{Name: "marked", NEEBoundingSphere: structureBound}},
		}},
	}
	camera := scene.NewCamera(&vec3.T{}, &vec3.T{0, 0, 1}, 1, 1)
	animation := scene.NewAnimation("bounds", 2, 2, 1, false, false).AddFrame(scene.NewFrame("bounds", 0, camera, root))
	path := filepath.Join(t.TempDir(), "bounds.render.zip")

	// Act
	require.NoError(t, WriteRenderFile(path, animation))
	restored, err := ReadRenderFile(path)

	// Assert
	require.NoError(t, err)
	require.Equal(t, root, restored.Frames[0].SceneNode)
}

// TestLegacySceneWithoutNEEBoundingSpheres verifies that older scene data loads with no sampling targets.
func TestLegacySceneWithoutNEEBoundingSpheres(t *testing.T) {
	// Arrange
	legacy := map[string]any{
		"child-nodes":      []any{map[string]any{}},
		"facet-structures": []any{map[string]any{"name": "legacy mesh"}},
	}
	data, err := msgpack.Marshal(legacy)
	require.NoError(t, err)

	// Act
	var node SceneNode
	require.NoError(t, msgpack.Unmarshal(data, &node))
	restored, err := newSerializer(nil).deserializeSceneNode(&node)

	// Assert
	require.NoError(t, err)
	require.Nil(t, restored.NEEBoundingSphere)
	require.Nil(t, restored.ChildNodes[0].NEEBoundingSphere)
	require.Nil(t, restored.FacetStructures[0].NEEBoundingSphere)
	require.Equal(t, "legacy mesh", restored.FacetStructures[0].Name)
}

// TestInvalidNEEBoundingSphereOrigin verifies that invalid center references produce a read error.
func TestInvalidNEEBoundingSphereOrigin(t *testing.T) {
	for _, tt := range []struct {
		name string
		node *SceneNode
	}{
		{"missing center on node", &SceneNode{NEEBoundingSphere: &NEEBoundingSphere{Radius: 2}}},
		{"unknown center on mesh", &SceneNode{FacetStructures: []*FacetStructure{{NEEBoundingSphere: &NEEBoundingSphere{Origin: 2, Radius: 2}}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			reader := &serializer{sv: []*vec3.T{{}}}

			// Act
			_, err := reader.deserializeSceneNode(tt.node)

			// Assert
			require.ErrorContains(t, err, "NEE bounding sphere origin index")
		})
	}
}
