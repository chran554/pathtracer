package main

import (
	"math"
	"math/rand"
	"testing"

	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

// TestNEEMeanRadiance checks the Lambertian integral with absent, tight and overlapping
// targets, including a guided continuation that must transmit before seeing emission.
func TestNEEMeanRadiance(t *testing.T) {
	// Arrange
	const distance, radius, draws = 10000., 2000., 80000
	center := &vec3.T{0, 0, distance}
	tight := &scene.NEEBoundingSphere{Origin: center, Radius: radius}
	overlap := &scene.NEEBoundingSphere{Origin: &vec3.T{radius * 0.6, 0, distance}, Radius: radius}
	white := scene.NewMaterial().T(0, false, 1)
	receiver := testDisc(&vec3.T{}, &vec3.UnitZ, distance, white)
	source := scene.NewSphere(center, radius, scene.NewMaterial().E(color.White, 1, true))
	clearWindow := testDisc(&vec3.T{0, 0, distance / 2}, &vec3.UnitZ, distance, scene.NewMaterial().T(1, false, 1))
	ray := &scene.Ray{Origin: &vec3.T{0, 0, 1}, Heading: &vec3.T{0, 0, -1}}
	media := []*scene.Material{white}
	camera := &scene.Camera{RenderType: scene.Pathtracing, RecursionDepth: 2}

	for _, tc := range []struct {
		name    string
		targets []*scene.NEEBoundingSphere
		window  bool
	}{
		{"ordinary", nil, false},
		{"one", []*scene.NEEBoundingSphere{tight}, false},
		{"overlap", []*scene.NEEBoundingSphere{tight, overlap}, false},
		{"overlap and transmission", []*scene.NEEBoundingSphere{tight, overlap}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &scene.SceneNode{FacetStructures: []*scene.FacetStructure{receiver}, Spheres: []*scene.Sphere{source}}
			if tc.window {
				node.FacetStructures = append(node.FacetStructures, clearWindow)
			}
			rng := rand.New(rand.NewSource(542))
			// Act
			var mean, squaredDeviations float64
			for i := 1; i <= draws; i++ {
				radiance := tracePathSampledWithNeeTargets(ray, camera, node, 0, media, rng.Float64, tc.targets)
				delta := float64(radiance.R) - mean
				mean += delta / float64(i)
				squaredDeviations += delta * (float64(radiance.R) - mean)
			}

			// Assert
			// Unit-albedo Lambertian response to a centered spherical emitter is sin²(alpha).
			const expected = radius * radius / (distance * distance)
			stderr := math.Sqrt(squaredDeviations / (draws - 1) / draws)
			t.Logf("mean %.9f, standard error %.3g, analytic %.9f", mean, stderr, expected)
			if !(math.Abs(mean-expected) <= 6*stderr+1e-8) {
				t.Fatalf("mean %g outside expected sampling uncertainty", mean)
			}
		})
	}
}
