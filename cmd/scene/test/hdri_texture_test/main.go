package main

import (
	"fmt"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"
	"pathtracer/internal/pkg/util"

	"github.com/ungerik/go3d/float64/vec3"
)

const (
	animationName = "hdri_texture_test"

	amountAnimationFrames = 1

	imageWidth    = 600
	imageHeight   = 400
	magnification = 2.0

	amountSamples = 1024 * 128

	apertureSize = 0.0

	envEmission = 1
	radius      = 100.0
	envRadius   = 510
)

func main() {
	animation := scene.NewAnimation(animationName, imageWidth, imageHeight, magnification, true, true)

	origin := &vec3.T{0, 0, 0}

	//textureEnvironment := scene.NewTextureReferenceOrPanic("textures/PBR/NightEnvironmentHDRI001_4K/NightEnvironmentHDRI001_4K_HDR 03.exr", scene.TextureTypeAlbedo) // Night on walk bridge
	textureEnvironment := scene.NewTextureReferenceOrPanic("textures/PBR/NightEnvironmentHDRI003_4K/NightEnvironmentHDRI003_4K_HDR 03.exr", scene.TextureTypeAlbedo) // Beach light by night
	//textureEnvironment := scene.NewTextureReferenceOrPanic("textures/equirectangular/DayEnvironmentHDRI009_4K_HDR 03.exr", scene.TextureTypeAlbedo) // Beach light by night
	environmentSphere := scene.NewSphere(origin, envRadius, scene.NewMaterial().
		E(color.White, envEmission, true).
		SP(textureEnvironment, origin, vec3.UnitZ.Inverted(), vec3.UnitY)).N("sky dome")

	environmentSphere.RotateY(origin, util.DegToRad(55))

	sphereOrigin := origin

	sphereMaterial := scene.NewMaterial().
		N("sphere").
		T(0.0, true, scene.RefractionIndex_Plastic)

	sphere := scene.NewSphere(sphereOrigin, radius, sphereMaterial)
	sphere.RotateX(sphere.Bounds().Center(), util.DegToRad(10)) // Tilt the sphere "side" slightly downwards (CCW)
	//sphere.RotateY(sphere.Bounds().Center(), util.DegToRad(-10)) // Rotate the sphere "side" slightly to the left (CW)

	scn := scene.NewSceneNode().S(environmentSphere, sphere)

	//animationStep := 1.0 / float64(amountAnimationFrames)
	for animationFrameIndex := range amountAnimationFrames {
		// animationProgress := float64(animationFrameIndex) * animationStep

		cameraOrigin := sphereOrigin.Added(&vec3.T{0, 100, -480})
		focusPoint := sphereOrigin
		camera := scene.NewCamera(&cameraOrigin, focusPoint, amountSamples, magnification).
			V(500).
			A(apertureSize, nil).
			D(3)

		fi := -1
		if fi > 1 {
			fi = animationFrameIndex
		}

		frame := scene.NewFrame(animation.AnimationName, fi, camera, scn)
		animation.AddFrame(frame)
	}

	filename := fmt.Sprintf("scene/%s.render.zip", animation.AnimationName)
	err := renderfile.WriteRenderFile(filename, animation)
	if err != nil {
		panic(err)
	}
}
