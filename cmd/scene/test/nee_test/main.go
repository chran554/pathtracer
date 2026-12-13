package main

import (
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/obj"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

const (
	animationName = "nee_test"

	imageWidth    = 800
	imageHeight   = 800
	magnification = 0.25

	maxRecursion = 16
	frameCount   = 12

	lampSize = 14
	emission = 100.0
	useNee   = true

	sphereRadius = 8
)

func main() {
	// Face the six diffuse walls toward the room interior.
	room := obj.NewBox(obj.BoxCenteredYPositive)
	room.ScaleUniform(&vec3.Zero, 100)
	room.ChangeWindingOrder()
	room.UpdateNormals()
	room.Material = scene.NewMaterial().N("walls").C(color.NewColorGrey(0.85))

	// The lamp flame is the only emitter and the target for next-event estimation.
	lamp := obj.NewKeroseneLamp2(lampSize, emission, 0, useNee)
	lamp.Translate(&vec3.T{-40, 0, 30})

	sphereMaterial := scene.NewMaterial().N("diffuse sphere").C(color.NewColor(0.85, 0.75, 0.65))
	sphere := scene.NewSphere(&vec3.T{10, sphereRadius, 40}, sphereRadius, sphereMaterial)
	roomScene := scene.NewSceneNode().FS(room, lamp).S(sphere)

	// Keep the view fixed across the sample-count sweep.
	eye := &vec3.T{40, 18, -42}
	lookAt := &vec3.T{4, 44, 50}
	animation := scene.NewAnimation(animationName, imageWidth, imageHeight, magnification, true, true)
	for frameIndex := range frameCount {
		amountSamples := 1 << (frameIndex + 0)
		camera := scene.NewCamera(eye, lookAt, amountSamples, magnification).V(590).D(maxRecursion)
		animation.AddFrame(scene.NewFrame(animationName, frameIndex, camera, roomScene))
	}

	if err := renderfile.WriteRenderFile("scene/"+animationName+".render.zip", animation); err != nil {
		panic(err)
	}
}
