package main

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

// BenchmarkNEEEqualTimeImage compares linear RGB error at equal wall time for a small spherical emitter.
func BenchmarkNEEEqualTimeImage(b *testing.B) {
	const width = 12
	const budget = 300 * time.Millisecond
	const referenceSPP = 16384
	type imageRGB [width * width][3]float64

	// Arrange a white Lambertian plane and a colored, uniformly radiating sphere.
	center := &vec3.T{0.6, -0.3, 4}
	const radius = 0.3
	emitted := [3]float64{8, 4, 2}
	emitter := scene.NewMaterial().E(color.NewColor(emitted[0], emitted[1], emitted[2]), 1, true)
	receiver := scene.NewMaterial().T(0, false, 1)
	lightNode := scene.NewSceneNode().S(scene.NewSphere(center, radius, emitter))
	lightNode.NEEBoundingSphere = &scene.NEEBoundingSphere{Origin: center, Radius: radius}
	root := scene.NewSceneNode().FS(testDisc(&vec3.Zero, &vec3.UnitZ, 5, receiver))
	root.ChildNodes = []*scene.SceneNode{lightNode}
	targets, err := collectNEETargets(root)
	if err != nil {
		b.Fatal(err)
	}
	camera := &scene.Camera{RenderType: scene.Pathtracing, RecursionDepth: 1}
	media := []*scene.Material{scene.NewMaterial().T(1, true, 1)}

	// Use a single orthographic primary ray per pixel to isolate integration error.
	heading := vec3.T{0, 0, -1}
	var rays [width * width]scene.Ray
	var analytic imageRGB
	for pixel := range rays {
		x := (float64(pixel%width)+0.5)/width*4 - 2
		y := (float64(pixel/width)+0.5)/width*4 - 2
		rays[pixel] = scene.Ray{Origin: &vec3.T{x, y, 1}, Heading: &heading}

		// The integral of cosine over the light cone is π(r/d)² cos(axis, normal).
		// Use the actual bounce origin so surface offsets do not enter the error metric.
		toLight := center.Subed(&vec3.T{x, y, epsilonDistance})
		distance := toLight.Length()
		for channel, radiance := range emitted {
			analytic[pixel][channel] = radiance * radius * radius * toLight[2] / math.Pow(distance, 3)
		}
	}

	// Each pass gives every pixel one primary path. Finish complete passes to
	// avoid giving part of the image a different sample count at the deadline.
	render := func(seed int64, bounds []*scene.NEEBoundingSphere, limit time.Duration, maxSPP int) (imageRGB, int, time.Duration) {
		random := rand.New(rand.NewSource(seed)).Float64
		var image imageRGB
		start := time.Now()
		var spp int
		for {
			for pixel := range rays {
				sample := tracePathSampledWithNeeTargets(&rays[pixel], camera, root, 0, media, random, bounds)
				image[pixel][0] += float64(sample.R)
				image[pixel][1] += float64(sample.G)
				image[pixel][2] += float64(sample.B)
			}
			spp++
			if spp == maxSPP || (limit > 0 && time.Since(start) >= limit) {
				break
			}
		}
		elapsed := time.Since(start)
		for pixel := range image {
			for channel := range image[pixel] {
				image[pixel][channel] /= float64(spp)
			}
		}
		return image, spp, elapsed
	}
	rmse := func(image, reference *imageRGB) float64 {
		var squared float64
		for pixel := range image {
			for channel, value := range image[pixel] {
				diff := value - reference[pixel][channel]
				squared += diff * diff
			}
		}
		return math.Sqrt(squared / float64(len(image)*3))
	}
	reference, _, _ := render(509, targets, 0, referenceSPP)
	b.Logf("%d spp independent reference vs analytic linear RGB RMSE %.6g", referenceSPP, rmse(&reference, &analytic))

	// Act and assert separately for each seed and alternate estimator order.
	seeds := []int64{17, 61, 103, 241}
	b.ResetTimer()
	for range b.N {
		for index, seed := range seeds {
			var analyticError, referenceError [2]float64
			for _, mode := range []int{index % 2, 1 - index%2} {
				var bounds []*scene.NEEBoundingSphere
				name := "baseline"
				if mode == 1 {
					bounds, name = targets, "NEE"
				}
				image, spp, elapsed := render(seed, bounds, budget, 0)
				analyticError[mode] = rmse(&image, &analytic)
				referenceError[mode] = rmse(&image, &reference)
				b.Logf("seed %d %s: %d primary paths (%d spp), %.1f ms, analytic RMSE %.6g, reference RMSE %.6g",
					seed, name, len(rays)*spp, spp, elapsed.Seconds()*1000, analyticError[mode], referenceError[mode])
			}
			if !(analyticError[1] < analyticError[0] && referenceError[1] < referenceError[0]) {
				b.Fatalf("seed %d: NEE must reduce error against both references", seed)
			}
		}
	}
}
