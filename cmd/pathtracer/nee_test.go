package main

import (
	"math"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/scene"
	"testing"

	"github.com/ungerik/go3d/float64/vec3"
)

// TestTargetConeSampling verifies uniform solid-angle sampling outside, on, and inside a sphere.
func TestTargetConeSampling(t *testing.T) {
	// Arrange
	cases := []struct {
		name       string
		distance   float64
		wantHeight float64
	}{
		{"outside", 2, 1 - math.Sqrt(0.75)},
		{"boundary", 1, 1},
		{"inside", 0.5, 2},
		{"center", 0, 2},
		{"distant", 1e12, 0.5e-24},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := &scene.NEEBoundingSphere{Origin: &vec3.T{0, tc.distance, 0}, Radius: 1}
			cone := targetCone(&vec3.Zero, target)
			if math.Abs(cone.height-tc.wantHeight) > 1e-14*tc.wantHeight {
				t.Fatalf("cone height %g, want %g", cone.height, tc.wantHeight)
			}
			for _, axial := range []float64{0, 0.25, 0.5, 0.75, 0.99999} {
				for _, azimuth := range []float64{0, 0.17, 0.5, 0.82} {
					// Act
					heading := cone.sample(axial, azimuth)
					chord := heading.Subed(&cone.axis)
					sampledHeight := chord.LengthSqr() / 2

					// Assert
					if !cone.contains(&heading) || math.Abs(heading.Length()-1) > 1e-14 ||
						math.Abs(sampledHeight-axial*tc.wantHeight) > 1e-14*tc.wantHeight {
						t.Fatalf("draws %g, %g produced direction %v with height %g", axial, azimuth, heading, sampledHeight)
					}
				}
			}
		})
	}
}

// TestTargetMixturePDF checks normalization for overlapping, disjoint, and enclosing targets.
func TestTargetMixturePDF(t *testing.T) {
	// Arrange
	targets := []*scene.NEEBoundingSphere{
		{Origin: &vec3.T{0, 0, 1}, Radius: 1}, // Positive Z hemisphere.
		{Origin: &vec3.T{0, 0, 1}, Radius: 1},
		{Origin: &vec3.T{0, 0, -1}, Radius: 1}, // Negative Z hemisphere.
		{Origin: &vec3.T{}, Radius: 2},         // All directions.
	}
	inverseSphereAngle := 1 / (4 * math.Pi)
	for _, tc := range []struct {
		heading vec3.T
		want    float64
	}{
		{vec3.UnitZ, 1.25 * inverseSphereAngle},
		{vec3.T{0, 0, -1}, 0.75 * inverseSphereAngle},
	} {
		// Act
		got := targetMixturePDF(&vec3.Zero, targets, &tc.heading)

		// Assert
		if math.Abs(got-tc.want) > 1e-15 {
			t.Fatalf("density for %v = %g, want %g", tc.heading, got, tc.want)
		}
	}
}

// TestDiffuseMISFactors verifies both proposal weights against the power heuristic and extreme density ratios.
func TestDiffuseMISFactors(t *testing.T) {
	// Arrange
	for _, tc := range []struct {
		p, q                  float64
		wantCosine, wantGuide float64
	}{
		{0, 1, 0, 0},
		{0.25, 0, 1, 0},
		{0.25, 0.25, 0.5, 0.5},
		{0.125, 0.25, 0.2, 0.4},
		{0.25, 0.125, 0.8, 0.4},
		{0.25, 1e200, 0, 2.5e-201},
	} {
		// Act
		cosine, guide := diffuseMISFactors(tc.p, tc.q)

		// Assert
		if math.Abs(cosine-tc.wantCosine) > 1e-14*tc.wantCosine || math.Abs(guide-tc.wantGuide) > 1e-14*tc.wantGuide {
			t.Fatalf("p=%g q=%g returned %g and %g, want %g and %g", tc.p, tc.q, cosine, guide, tc.wantCosine, tc.wantGuide)
		}
	}
}

// TestDiffuseGuidanceClipping verifies that each proposal survives when its companion falls outside the valid hemisphere.
func TestDiffuseGuidanceClipping(t *testing.T) {
	// Arrange
	base := [3]float64{0.25, 0.5, 1}
	view := vec3.UnitZ
	incoming := view.Inverted()
	for _, tc := range []struct {
		name            string
		ordinary        surfaceSample
		targetDirection vec3.T
		wantGuide       bool
	}{
		{"cosine clipped", surfaceSample{bounce: diffuseBounce}, view, true},
		{"guide clipped", surfaceSample{&view, base, diffuseBounce}, incoming, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			targets := []*scene.NEEBoundingSphere{{Origin: &tc.targetDirection, Radius: 1}}
			// Act
			ordinary, guided := splitDiffuseSample(tc.ordinary, &vec3.Zero, targets, base, &view, &view, &incoming, 0, 1, 1.5, scriptedScatterDraws(t, 0, 0, 0))

			// Assert
			if (guided.heading != nil) != tc.wantGuide || ordinary.heading != tc.ordinary.heading {
				t.Fatalf("unexpected headings: ordinary %v, guide %v", ordinary.heading, guided.heading)
			}
			if !tc.wantGuide {
				if ordinary.weight != base {
					t.Fatalf("ordinary weight outside guide support %v, want %v", ordinary.weight, base)
				}
				return
			}

			// At normal incidence the cosine PDF is twice the uniform hemisphere PDF.
			// The dielectric entrance transmission cancels the diffuse branch probability.
			for i, value := range base {
				want := value * 0.96 * 0.4
				if math.Abs(guided.weight[i]-want) > 1e-14 {
					t.Fatalf("guided channel %d = %g, want %g", i, guided.weight[i], want)
				}
			}
		})
	}
}

// TestDiffuseGuidanceRecursion verifies that only the ordinary continuation splits at its next diffuse hit.
func TestDiffuseGuidanceRecursion(t *testing.T) {
	// Arrange
	floor := scene.NewMaterial().T(0, false, 1).E(color.White, 1, false)
	ceiling := scene.NewMaterial().T(0, false, 1)
	world := scene.NewSceneNode().FS(
		testDisc(&vec3.Zero, &vec3.UnitZ, 20, floor),
		testDisc(&vec3.T{0, 0, 2}, &vec3.UnitZ, 20, ceiling),
	)
	targets := []*scene.NEEBoundingSphere{{Origin: &vec3.T{0, 0, 1}, Radius: 3}}
	ray := &scene.Ray{Origin: &vec3.T{0, 0, 1}, Heading: &vec3.T{0, 0, -1}}
	camera := &scene.Camera{RenderType: scene.Pathtracing, RecursionDepth: 2}

	// Act
	// Zero draws send cosine samples along their normals, and full-sphere guides along +Z.
	radiance := tracePathSampledWithNeeTargets(ray, camera, world, 0, []*scene.Material{ceiling}, func() float64 { return 0 }, targets)

	// Assert
	// At the floor, cosine PDF = 4 * guide PDF. At the ceiling the +Z guide is clipped.
	// Only the ordinary child applies MIS again when sampling the emitting floor below.
	const cosineFactor, guideFactor = 16.0 / 17, 4.0 / 17
	const want = 1 + cosineFactor*cosineFactor + guideFactor
	for _, channel := range []float32{radiance.R, radiance.G, radiance.B} {
		if math.Abs(float64(channel)-want) > 1e-6 {
			t.Fatalf("radiance %v, want RGB %g", radiance, want)
		}
	}
	if radiance.A != 1 {
		t.Fatalf("hit alpha %g, want one", radiance.A)
	}
}
