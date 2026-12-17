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
	magnification = 0.75

	maxRecursion = 16
	frameCount   = 16

	lampRadius = 1.0
	lampSize   = lampRadius * 2
	emission   = 20.0
	useNee     = false

	sphereRadius = 8
)

func main() {
	// Face the six diffuse walls toward the room interior.
	room := obj.NewBox(obj.BoxCenteredYPositive)
	room.Scale(&vec3.Zero, &vec3.T{100, 75, 100})
	room.ChangeWindingOrder()
	room.UpdateNormals()
	room.Material = scene.NewMaterial().N("walls").C(color.NewColorGrey(0.85)).T(0.0, false, scene.RefractionIndex_Air)

	// The lamp flame is the only emitter and the target for next-event estimation.
	lampMaterial := scene.NewMaterial().N("lamp").E(color.KelvinTemperatureColor2(3000), emission, true)
	lamp := scene.NewSphere(&vec3.T{-30, lampRadius * 2, 30}, lampRadius, lampMaterial)

	sphereMaterial := scene.NewMaterial().N("diffuse sphere").C(color.NewColor(0.85, 0.65, 0.55)).T(0.0, false, scene.RefractionIndex_Air)
	sphere := scene.NewSphere(&vec3.T{10, sphereRadius, 40}, sphereRadius, sphereMaterial)
	roomScene := scene.NewSceneNode().FS(room).S(sphere).S(lamp)

	if useNee {
		roomScene.NEEBoundingSphere = &scene.NEEBoundingSphere{Origin: &vec3.T{lamp.Origin[0], lamp.Origin[1], lamp.Origin[2]}, Radius: lampRadius}
	}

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
