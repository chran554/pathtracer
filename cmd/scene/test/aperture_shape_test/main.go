package main

import (
	"fmt"
	"math"
	"math/rand"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/floatimage"
	"pathtracer/internal/pkg/obj"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

// "Lonesome Gopher in love" scene

const (
	environmentEnvironMap     = "textures/equirectangular/sunset horizon 2800x1400.jpg"
	environmentRadius         = 100.0 * 1000.0
	environmentEmissionFactor = 0.15

	animationName = "aperture_shape_test"
	amountFrames  = 1

	imageWidth    = 1280
	imageHeight   = 1024
	magnification = 1.0

	amountSamples = 512 * 2 * 10

	gopherLightEmissionFactor = 0.0 // 75.0

	lampEmissionFactor = 1.5

	amountSpheres = 1000
	sphereRadius  = 250.0

	sphereMinDistance = -1500.0
	sphereMaxDistance = environmentRadius * 0.3

	apertureSize = 20.0 //500.0
)

func main() {
	// Environment sphere

	skyDomeOrigin := vec3.T{0, 0, 0}
	skyDomeMaterial := scene.NewMaterial().
		E(color.White, environmentEmissionFactor, true).
		SP(scene.NewTextureReferenceOrPanic(environmentEnvironMap, scene.TextureTypeAlbedo), &skyDomeOrigin, vec3.T{0, 0, 1}, vec3.T{0, 1, 0})
	skyDome := scene.NewSphere(&skyDomeOrigin, environmentRadius, skyDomeMaterial).N("sky dome")

	// Gopher

	gopher := obj.NewGopher(600)
	gopher.RotateY(&vec3.Zero, math.Pi*7.0/8.0)
	gopher.UpdateBounds()
	gopher.Translate(&vec3.T{0, -gopher.Bounds.Ymin, -gopher.Bounds.Zmin * 0.8})
	gopher.UpdateBounds()

	gopherLightPosition := vec3.T{gopher.Bounds.Center()[0] - 350, gopher.Bounds.Center()[1] + 350, gopher.Bounds.Center()[2] - 700}
	gopherLightMaterial := scene.NewMaterial().E(color.NewColorKelvin(5000), gopherLightEmissionFactor, true)
	gopherLight := scene.NewSphere(&gopherLightPosition, 80, gopherLightMaterial).N("Gopher light")

	// Ground

	groundProjection := scene.NewParallelImageProjection(scene.NewTextureReferenceOrPanic("textures/ground/soil-cracked.png", scene.TextureTypeAlbedo), &vec3.T{0, 0, 0}, vec3.UnitX.Scaled(gopher.Bounds.SizeY()*2), vec3.UnitZ.Scaled(gopher.Bounds.SizeY()*2))
	groundMaterial := scene.NewMaterial().N("Ground material").P(groundProjection)
	ground := obj.NewDiscFacetStructure(&vec3.T{0, 0, 0}, &vec3.UnitY, environmentRadius, 36)
	ground.Material = groundMaterial
	ground.Name = "Ground"

	// Spheres

	childSceneNode := scene.NewSceneNode()
	for range amountSpheres {
		sphere := getSphere(sphereRadius, sphereMinDistance, sphereMaxDistance)
		childSceneNode.S(sphere)
	}

	scn := scene.NewSceneNode().
		S(skyDome, gopherLight).
		FS(gopher, ground).
		SN(childSceneNode)

	startAngle := math.Pi / 2.0
	xPosMax := 250.0
	yPosMax := gopher.Bounds.SizeY() * 0.75
	yPosMin := gopher.Bounds.SizeY() * 0.15

	animation := scene.NewAnimation(animationName, imageWidth, imageHeight, magnification, false, false)

	for frameIndex := range amountFrames {
		animationProgress := float64(frameIndex) / float64(amountFrames)

		focusPoint := vec3.T{0, gopher.Bounds.SizeY() * 0.75, 0}

		angle := animationProgress * 2.0 * math.Pi
		xPos := xPosMax * math.Cos(angle+startAngle)
		yPos := yPosMin + (yPosMax-yPosMin)*(math.Sin(angle+startAngle)+1.0)/2.0
		cameraOrigin := vec3.T{xPos, yPos, -600}

		camera := scene.NewCamera(&cameraOrigin, &focusPoint, amountSamples, magnification).
			A(apertureSize, floatimage.ReferenceOrPanic("textures/aperture/heart.png")).
			V(600)

		frame := scene.NewFrame(animationName, frameIndex, camera, scn)

		animation.AddFrame(frame)
	}

	filename := fmt.Sprintf("scene/%s.render.zip", animation.AnimationName)
	err := renderfile.WriteRenderFile(filename, animation)
	if err != nil {
		panic(err)
	}
}

func getSphere(radius float64, minDistance, maxDistance float64) *scene.Sphere {
	r := 0.50 + rand.Float64()*0.50
	g := 0.35 + rand.Float64()*0.45
	b := 0.35 + rand.Float64()*0.45

	sphereColor := color.NewColor(r, g, b)

	sphereMaterial := scene.NewMaterial().
		C(sphereColor).
		E(sphereColor, lampEmissionFactor, true)

	x := (rand.Float64() - 0.5) * 2 * (maxDistance * 2 / 2.0)
	y := math.Pow(rand.Float64(), 2.0) * (maxDistance * 2 / 2.0)
	z := minDistance + rand.Float64()*(maxDistance-minDistance)

	origin := vec3.T{x, y, z}

	return scene.NewSphere(&origin, radius, sphereMaterial)
}
