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
	animationName = "pokemon_tangela"

	amountFrames = 1

	amountSamples = 1024 * 3 * 3 * 2

	imageWidth    = 800
	imageHeight   = 600
	magnification = 1.0
)

func main() {
	// Ground
	groundTexture := scene.NewTextureReferenceOrPanic("textures/floor/Calacatta-Vena-French-Pattern-Architextures.jpg", scene.TextureTypeAlbedo)
	groundMaterial := scene.NewMaterial().
		C(color.White.Copy().Multiply(0.2)).
		PP(groundTexture, &vec3.T{0, 0, 0}, vec3.UnitX.Scaled(150), vec3.UnitZ.Scaled(150))
	ground := obj.NewDiscFacetStructure(&vec3.T{0, 0, 0}, &vec3.UnitY, 5000.0, 36)
	ground.Material = groundMaterial
	ground.Name = "ground"

	// Object
	object := obj.NewPokemonTangela(200.0)
	object.RotateY(&vec3.Zero, math.Pi*7.0/8.0)

	lightMaterial := scene.NewMaterial().E(color.KelvinTemperatureColor2(5500), 50, true)
	light := scene.NewSphere(&vec3.T{-150, 250, -175}, 30.0, lightMaterial).N("light")

	scn := scene.NewSceneNode().
		S(light).
		FS(ground, object)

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
	cameraOrigin := &vec3.T{0, 200, -400}
	focusPoint := &vec3.T{0, 100, 0}

	// Animation
	angle := (math.Pi / 2.0) * animationProgress
	scene.RotateY(cameraOrigin, &vec3.Zero, angle)
	scene.RotateY(focusPoint, &vec3.Zero, angle)

	heading := focusPoint.Subed(cameraOrigin)
	focusDistance := heading.Length() - 150.0

	return scene.NewCamera(cameraOrigin, focusPoint, amountSamples, magnification).F(focusDistance)
}
