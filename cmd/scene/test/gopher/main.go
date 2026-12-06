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
	animationName = "gopher"

	amountFrames = 1

	amountSamples = 1024 * 4 * 3

	imageWidth    = 400
	imageHeight   = 500
	magnification = 1.0
)

func main() {
	// Sky
	groundMaterial := scene.NewMaterial().PP(
		scene.NewTextureReferenceOrPanic("textures/floor/Calacatta-Vena-French-Pattern-Architextures.jpg", scene.TextureTypeAlbedo),
		&vec3.T{0, 0, 0},
		vec3.UnitX.Scaled(150),
		vec3.UnitZ.Scaled(150),
	)
	ground := obj.NewDiscFacetStructure(&vec3.T{0, 0, 0}, &vec3.UnitY, 5000.0, 36)
	ground.Material = groundMaterial
	ground.Name = "ground"

	// Sky
	skyMaterial := scene.NewMaterial().
		E(color.White, 0.5, true).
		SP(scene.NewTextureReferenceOrPanic("textures/equirectangular/wirebox 6192x3098.png", scene.TextureTypeAlbedo), &vec3.T{0, 0, 0}, vec3.UnitX, vec3.UnitY)
	skyDome := scene.NewSphere(&vec3.T{0, 0, 0}, 5000, skyMaterial).N("sky dome")

	// Gopher
	gopher := obj.NewGopher(200.0)
	gopher.Translate(&vec3.T{0, -gopher.Bounds.Ymin, 0})
	gopher.ScaleUniform(&vec3.Zero, 2.0)
	gopher.RotateY(&vec3.Zero, math.Pi*5.0/6.0)
	gopher.Translate(&vec3.T{0, 0, 0})
	gopher.UpdateBounds()

	gopherLightMaterial := scene.NewMaterial().E(color.NewColor(6.0, 5.3, 4.5), 20, true)
	gopherLight := scene.NewSphere(&vec3.T{-150, 250, -175}, 15.0, gopherLightMaterial).N("Gopher light")

	scn := scene.NewSceneNode().
		S(gopherLight, skyDome).
		FS(ground, gopher)

	animation := scene.NewAnimation(animationName, imageWidth, imageHeight, magnification, false, false)

	for frameIndex := range amountFrames {
		animationProgress := float64(frameIndex) / float64(amountFrames)

		camera := getCamera(animationProgress)
		frame := scene.NewFrame(animationName, -1, camera, scn)
		animation.AddFrame(frame)
	}

	filename := fmt.Sprintf("scene/%s.render.zip", animation.AnimationName)
	err := renderfile.WriteRenderFile(filename, animation)
	if err != nil {
		panic(err)
	}
}

func getCamera(animationProgress float64) *scene.Camera {
	cameraOrigin := &vec3.T{0, 200, -800}
	focusPoint := &vec3.T{0, 150, 0}

	// Animation
	angle := (math.Pi / 2.0) * animationProgress
	scene.RotateY(cameraOrigin, &vec3.Zero, angle)
	scene.RotateY(focusPoint, &vec3.Zero, angle)

	heading := focusPoint.Subed(cameraOrigin)
	focusDistance := heading.Length() * 1.75

	return scene.NewCamera(cameraOrigin, focusPoint, amountSamples, magnification).F(focusDistance)
}
