package main

import (
	"fmt"
	"math"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/obj"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

const (
	animationName = "tessellated_sphere_transform"

	environmentEnvironMap     = "textures/equirectangular/sunset horizon 2800x1400.jpg"
	environmentRadius         = 500.0 * 1000.0
	environmentEmissionFactor = 1.0

	amountFrames = 180

	imageWidth    = 200
	imageHeight   = 250
	magnification = 2.0

	amountSamples = 512 * 2 * 8
	maxRecursion  = 5

	apertureSize = 1.5
)

func main() {
	animation := scene.NewAnimation(animationName, imageWidth, imageHeight, magnification, false, false)

	// Sphere
	tessellatedSphere := obj.NewTessellatedSphere(5, false)
	tessellatedSphere.Material = scene.NewMaterial().N("tessellated sphere").M(0, 0.1)

	objectHeight := 60.0
	objectWidth := 30.0
	objectDepth := 6.0
	amountTwistTurns := 1.5

	tessellatedSphere.Translate(&vec3.T{0, -tessellatedSphere.Bounds.Ymin, 0}) // diameter 2 units
	tessellatedSphere.Scale(&vec3.Zero, &vec3.T{objectWidth / 2.0, objectHeight / 2.0, objectDepth / 2.0})
	tessellatedSphere.TwistY(&vec3.Zero, amountTwistTurns*(math.Pi*2)/objectHeight)
	tessellatedSphere.UpdateVertexNormals(false)
	tessellatedSphereBounds := tessellatedSphere.UpdateBounds()

	// Sky dome
	skyDomeOrigin := vec3.T{0, 0, 0}
	skyDomeMaterial := scene.NewMaterial().
		E(color.White, environmentEmissionFactor, true).
		SP(scene.NewTextureReferenceOrPanic(environmentEnvironMap, scene.TextureTypeAlbedo), &skyDomeOrigin, vec3.T{-0.2, 0, -1}, vec3.T{0, 1, 0})
	skyDome := scene.NewSphere(&skyDomeOrigin, environmentRadius, skyDomeMaterial).N("sky dome")

	// Ground
	groundMaterial := scene.NewMaterial().N("Ground material").PP(
		scene.NewTextureReferenceOrPanic("textures/ground/soil-cracked.png", scene.TextureTypeAlbedo),
		&vec3.T{0, 0, 0},
		vec3.UnitX.Scaled(150),
		vec3.UnitZ.Scaled(150),
	)
	ground := obj.NewDiscFacetStructure(&vec3.T{0, 0, 0}, &vec3.UnitY, environmentRadius, 36)
	ground.Material = groundMaterial
	ground.Name = "Ground"

	// Camera
	cameraOrigin := tessellatedSphereBounds.Center().Add(&vec3.T{25, 10, -250})
	cameraFocusPoint := tessellatedSphereBounds.Center().Add(&vec3.T{0, 0, -(tessellatedSphereBounds.SizeZ() / 2) * 0.8})
	camera := scene.NewCamera(cameraOrigin, cameraFocusPoint, amountSamples, magnification).D(maxRecursion).A(apertureSize, nil)

	//for frameIndex := 0; frameIndex < amountFrames; frameIndex++ {
	for frameIndex := 88; frameIndex < 89; frameIndex++ {
		animationProgress := float64(frameIndex) / float64(amountFrames)

		// Lamp
		lampMaterial := scene.NewMaterial().N("lamp").E(color.White, 50.0, true)
		lamp := scene.NewSphere(&vec3.T{300, 150, -150}, 50, lampMaterial).N("lamp")
		lamp.RotateY(tessellatedSphere.Bounds.Center(), -math.Pi/4+animationProgress*math.Pi/2)

		scn := scene.NewSceneNode().S(skyDome, lamp).FS(ground, tessellatedSphere)
		frame := scene.NewFrame(animation.AnimationName, frameIndex, camera, scn)
		animation.AddFrame(frame)
	}

	filename := fmt.Sprintf("scene/%s.render.zip", animation.AnimationName)
	err := renderfile.WriteRenderFile(filename, animation)
	if err != nil {
		panic(err)
	}
}
