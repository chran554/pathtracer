package renderfile

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/floatimage"
	"pathtracer/internal/pkg/scene"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/ungerik/go3d/float64/vec3"
	"github.com/vmihailenco/msgpack/v5"
)

func TestAnimationImageOutputFlags(t *testing.T) {
	for _, tc := range []struct {
		name     string
		exr, raw bool
	}{
		{"neither", false, false},
		{"exr", true, false},
		{"raw", false, true},
		{"both", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			animation := scene.NewAnimation(tc.name, 2, 2, 1, tc.exr, false)
			require.False(t, animation.WriteRawImageFile)
			animation.WriteRawImageFile = tc.raw
			path := filepath.Join(t.TempDir(), "scene.render.zip")
			require.NoError(t, WriteRenderFile(path, animation))

			archive, err := zip.OpenReader(path)
			require.NoError(t, err)
			defer archive.Close()
			entry, err := archive.Open("animation.json")
			require.NoError(t, err)
			defer entry.Close()
			var metadata map[string]any
			require.NoError(t, json.NewDecoder(entry).Decode(&metadata))
			require.Equal(t, tc.exr, metadata["write-exr-image-file"])

			restored, err := ReadRenderFile(path)
			require.NoError(t, err)
			require.Equal(t, tc.exr, restored.WriteExrImageFile)
			require.Equal(t, tc.raw, restored.WriteRawImageFile)
		})
	}
}

func TestLegacyRawImageOutputFlag(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.render.zip")
	file, err := os.Create(path)
	require.NoError(t, err)
	archive := zip.NewWriter(file)
	entry, err := archive.Create("animation.json")
	require.NoError(t, err)
	_, err = entry.Write([]byte(`{"name":"legacy","width":2,"height":2,"write-raw-image-file":true}`))
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, file.Close())

	restored, err := ReadRenderFile(path)
	require.NoError(t, err)
	require.True(t, restored.WriteRawImageFile)
	require.False(t, restored.WriteExrImageFile)
}

// TestSharedAlbedoAndScalarImage verifies scalar maps retain linear samples when sharing an albedo image.
func TestSharedAlbedoAndScalarImage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shared-gray.png")
	file, err := os.Create(path)
	require.NoError(t, err)
	pixels := image.NewGray(image.Rect(0, 0, 1, 1))
	pixels.Pix[0] = 128
	require.NoError(t, png.Encode(file, pixels))
	require.NoError(t, file.Close())

	projections := roundTripTextureRoles(t, path, scene.TextureTypeAlbedo, scene.TextureTypeTransparency, scene.TextureTypeCoverage)
	assert.InDelta(t, 0.21586, projections[0].Texture.Image.GetPixel(0, 0).ChannelAverage(), 1e-5)
	assert.InDelta(t, 128.0/255, projections[1].Texture.Image.GetPixel(0, 0).ChannelAverage(), 1e-6)
	assert.Equal(t, scene.TextureTypeCoverage, projections[2].Texture.Type)
	assert.InDelta(t, 128.0/255, projections[2].Texture.Image.GetPixel(0, 0).ChannelAverage(), 1e-6)
}

func TestSharedEXRTexture(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.texture")
	image := floatimage.NewFloatImage(path, 1, 1)
	pixel := color.NewColorRGBA(0.5, 1.5, 0.5, 0.25)
	image.SetPixel(0, 0, pixel)
	require.NoError(t, floatimage.WriteEXRImage(path, image, 1, nil))

	projections := roundTripTextureRoles(t, path, scene.TextureTypeAlbedo, scene.TextureTypeNormalMap_OpenGL,
		scene.TextureTypeNormalMap_DirectX, scene.TextureTypeRoughness)
	assert.Equal(t, pixel, projections[0].Texture.Image.GetPixel(0, 0))
	assert.Equal(t, color.NewColorRGBA(0, 1, 0, 0.25), projections[1].Texture.Image.GetPixel(0, 0))
	assert.Equal(t, color.NewColorRGBA(0, -1, 0, 0.25), projections[2].Texture.Image.GetPixel(0, 0))
	assert.Equal(t, pixel, projections[3].Texture.Image.GetPixel(0, 0))
}

func roundTripTextureRoles(t *testing.T, path string, kinds ...scene.TextureType) []*scene.ImageProjection {
	t.Helper()
	source := floatimage.ReferenceOrPanic(path)
	material := scene.NewMaterial().C(color.WhiteTransparent).T(1, true, 1)
	for _, kind := range kinds {
		material.PP(scene.NewTexture(source, kind), &vec3.Zero, vec3.UnitX, vec3.UnitY)
	}
	node := scene.NewSceneNode().S(scene.NewSphere(&vec3.Zero, 1, material))
	camera := scene.NewCamera(&vec3.UnitZ, &vec3.Zero, 1, 1)
	animation := scene.NewAnimation("shared texture", 2, 2, 1, false, false).AddFrame(scene.NewFrame("frame", 0, camera, node))
	archive := filepath.Join(t.TempDir(), "scene.zip")
	require.NoError(t, WriteRenderFile(archive, animation))
	restored, err := ReadRenderFile(archive)
	require.NoError(t, err)
	return restored.Frames[0].SceneNode.Spheres[0].Material.Projections
}

func TestAbsorptionSerialization(t *testing.T) {
	for _, tc := range []struct {
		name       string
		absorption *color.Color
	}{
		{"legacy no absorption", nil},
		{"zero absorption", color.Black},
		{"colored absorption above one", color.NewColor(0.1, 2, 3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			material := scene.NewMaterial().T(1, true, 1.5).Absorb(tc.absorption)
			node := scene.NewSceneNode()
			node.Spheres = []*scene.Sphere{scene.NewSphere(&vec3.T{}, 1, material)}
			camera := scene.NewCamera(&vec3.T{0, 0, 3}, &vec3.T{}, 1, 1)
			animation := scene.NewAnimation("absorption", 2, 2, 1, false, false).
				AddFrame(scene.NewFrame("absorption", 0, camera, node))
			filename := filepath.Join(t.TempDir(), "absorption.render.zip")
			require.NoError(t, WriteRenderFile(filename, animation))
			restored, err := ReadRenderFile(filename)
			require.NoError(t, err)
			assert.Equal(t, material, restored.Frames[0].SceneNode.Spheres[0].Material)
		})
	}
}

func TestAnimationSerialization(t *testing.T) {
	// Create a simple animation
	cam := scene.NewCamera(&vec3.T{0, 0, 0}, &vec3.T{0, 0, -1}, 1, 1.0)
	node := scene.NewSceneNode()

	// Create a material with a projection and texture
	mat := scene.NewMaterial().N("TestMaterial").C(color.NewColor(1, 0, 0))
	proj := scene.NewParallelImageProjection(scene.NewTexture(nil, scene.TextureTypeAlbedo), &vec3.T{0, 0, 0}, vec3.T{1, 0, 0}, vec3.T{0, 1, 0})
	mat.P(proj)

	sphere := &scene.Sphere{
		Name:     "TestSphere",
		Origin:   &vec3.T{0, 0, -5},
		Radius:   1.0,
		Material: mat,
	}
	node.Spheres = append(node.Spheres, sphere)

	frame := scene.NewFrame("test_frame", 0, cam, node)
	anim := scene.NewAnimation("TestAnimation", 100, 100, 1.0, false, false)
	anim.AddFrame(frame)

	filename := "test_animation.render.zip"
	defer os.Remove(filename)

	// Serialize
	err := WriteRenderFile(filename, anim)
	assert.NoError(t, err)

	// Deserialize
	deserializedAnim, err := ReadRenderFile(filename)
	assert.NoError(t, err)
	assert.NotNil(t, deserializedAnim)
	assert.Equal(t, anim.AnimationName, deserializedAnim.AnimationName)
	assert.Equal(t, len(anim.Frames), len(deserializedAnim.Frames))

	// Check material and projection
	if len(deserializedAnim.Frames) > 0 {
		df := deserializedAnim.Frames[0]
		assert.Equal(t, 1, len(df.SceneNode.Spheres))
		ds := df.SceneNode.Spheres[0]
		assert.NotNil(t, ds.Material)
		assert.Equal(t, "TestMaterial", ds.Material.Name)
		assert.NotNil(t, ds.Material.Projections)
		assert.Equal(t, string(scene.ProjectionTypeParallel), string(ds.Material.Projections[0].Type))
	}
}

func TestProjectionTextureSerialization(t *testing.T) {
	// This test specifically checks the new TextureIndex slice in Projection
	// and the Projection slice in Material.

	tempFile := "test_proj.zip"
	defer os.Remove(tempFile)

	zipFile, _ := os.Create(tempFile)
	zw := zip.NewWriter(zipFile)
	s := newSerializer(zw)

	// Create a scene texture
	tex := &scene.Texture{
		Type:     scene.TextureTypeAlbedo,
		Strength: 0.8,
	}

	proj := &scene.ImageProjection{
		Type:    scene.ProjectionTypeParallel,
		Texture: tex,
		Origin:  &vec3.T{1, 2, 3},
		U:       &vec3.T{1, 0, 0},
		V:       &vec3.T{0, 1, 0},
	}

	// 1. Test serializeProjection
	serializedProj, err := s.serializeProjection(proj)
	assert.NoError(t, err)
	assert.NotNil(t, serializedProj)
	assert.Equal(t, 1, len(serializedProj.Texture))

	// 2. Test deserializeProjection
	// We need to simulate the serializer state (s.st, s.sv)
	s.st = append(s.st, tex)
	s.sv = append(s.sv, proj.Origin)
	s.sv = append(s.sv, proj.U)
	s.sv = append(s.sv, proj.V)

	deserializedProj, err := s.deserializeProjection(serializedProj)
	assert.NoError(t, err)
	assert.NotNil(t, deserializedProj)
	assert.NotNil(t, deserializedProj.Texture)
	assert.Equal(t, tex.Strength, deserializedProj.Texture.Strength)
	assert.Equal(t, proj.Origin, deserializedProj.Origin)

	zw.Close()
	zipFile.Close()
}

func TestMetallicRoughnessSerialization(t *testing.T) {
	for _, metallic := range []float64{0, 0.4, 1} {
		material := scene.NewMaterial().N("metallic").C(color.NewColor(0.8, 0.4, 0.1)).M(metallic, 0.35).T(0.6, true, 1.6)
		node := scene.NewSceneNode().S(scene.NewSphere(&vec3.T{}, 1, material))
		camera := scene.NewCamera(&vec3.T{0, 0, 3}, &vec3.T{}, 1, 1)
		animation := scene.NewAnimation("metallic", 2, 2, 1, false, false).AddFrame(scene.NewFrame("metallic", 0, camera, node))
		filename := filepath.Join(t.TempDir(), "metallic.render.zip")
		require.NoError(t, WriteRenderFile(filename, animation))
		restored, err := ReadRenderFile(filename)
		require.NoError(t, err)
		assert.Equal(t, material, restored.Frames[0].SceneNode.Spheres[0].Material)
	}
	// Check wire names explicitly, including removal of the obsolete parameters.
	data, err := msgpack.Marshal(Material{Metallicness: 0.4, Roughness: 0.35})
	require.NoError(t, err)
	var fields map[string]interface{}
	require.NoError(t, msgpack.Unmarshal(data, &fields))
	assert.Equal(t, 0.4, fields["metallicness"])
	for _, key := range []string{"glossiness", "diffuse", "colorize-reflection", "fresnel-max-reflection"} {
		assert.NotContains(t, fields, key)
	}
}

// TestSolidCoverageWarnings verifies save and load each report coverage once per affected solid material.
func TestSolidCoverageWarnings(t *testing.T) {
	// Arrange
	mask := scene.NewTexture(nil, scene.TextureTypeCoverage)
	solid := scene.NewMaterial().N("projected solid").T(0, true, 1).PP(mask, &vec3.Zero, vec3.UnitX, vec3.UnitY)
	thin := scene.NewMaterial().N("thin override").PP(mask, &vec3.Zero, vec3.UnitX, vec3.UnitY)
	facet := &scene.Facet{Vertices: []*vec3.T{&vec3.Zero, &vec3.UnitX, &vec3.UnitY}, Textures: []*scene.FacetTexture{{Texture: mask}}}
	parent := &scene.FacetStructure{
		Material: scene.NewMaterial().N("inherited solid").T(0, true, 1),
		FacetStructures: []*scene.FacetStructure{
			{Facets: []*scene.Facet{facet}},
			{Facets: []*scene.Facet{facet}},
			{Material: thin, Facets: []*scene.Facet{facet}},
		},
	}
	node := scene.NewSceneNode().SN(scene.NewSceneNode().FS(parent).S(scene.NewSphere(&vec3.Zero, 1, solid), scene.NewSphere(&vec3.UnitZ, 1, solid)))
	camera := scene.NewCamera(&vec3.UnitZ, &vec3.Zero, 1, 1)
	animation := scene.NewAnimation("coverage", 2, 2, 1, false, false).AddFrame(scene.NewFrame("frame", 0, camera, node))
	path := filepath.Join(t.TempDir(), "coverage.render.zip")
	saveLog, loadLog := new(bytes.Buffer), new(bytes.Buffer)
	originalWriter := log.Writer()
	t.Cleanup(func() { log.SetOutput(originalWriter) })

	// Act
	log.SetOutput(saveLog)
	require.NoError(t, WriteRenderFile(path, animation))
	log.SetOutput(loadLog)
	_, err := ReadRenderFile(path)
	require.NoError(t, err)

	// Assert
	for _, output := range []string{saveLog.String(), loadLog.String()} {
		require.Equal(t, 2, strings.Count(output, "coverage on a solid object has undefined behavior"))
		require.Contains(t, output, "projected solid")
		require.Contains(t, output, "inherited solid")
		require.NotContains(t, output, "thin override")
	}
}
