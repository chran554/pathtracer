package main

import (
	"fmt"
	"math"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/obj"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"
	"pathtracer/internal/pkg/util"

	"github.com/ungerik/go3d/float64/vec3"
)

const (
	amountAnimationFrames = 300
	amountSamples         = 256

	apertureSize = 1.5

	width         = 800
	height        = 600
	magnification = 0.25
)

func main() {
	size := 800.0 // 100 cm

	animation := scene.NewAnimation("heightmap_test", width, height, magnification, false, true)

	landscapeMaterial := scene.NewMaterial().N("Ground material").
		T(0.0, false, scene.RefractionIndex_Quartz).
		PP(
			scene.NewTextureReferenceOrPanic("textures/ground/soil-cracked-bright.png", scene.TextureTypeAlbedo),
			&vec3.T{0, 0, 0},
			vec3.UnitX.Scaled(75),
			vec3.UnitZ.Scaled(75),
		)
	landscape := obj.NewHeightMap("textures/height maps/test_heightmap.png", vec3.T{size, size / 7, size})
	landscape.UpdateVertexNormalsWithThreshold(false, 0)
	//landscape.UpdateVertexNormalsWithThreshold(false, 75)
	landscape.Material = landscapeMaterial

	groundDisc := obj.NewDiscFacetStructure(&vec3.Zero, &vec3.UnitY, 10*1000, 36)
	groundDisc.Material = landscapeMaterial

	skyDomeOrigin := &vec3.T{0, 0, 0}
	skyDomeMaterial := scene.NewMaterial().
		E(color.White, 3, true).
		SP(
			scene.NewTextureReferenceOrPanic("textures/equirectangular/sunset horizon 2800x1400.jpg", scene.TextureTypeAlbedo),
			skyDomeOrigin,
			vec3.T{-0.2, 0, -1},
			vec3.T{0, 1, 0},
		)
	skyDome := scene.NewSphere(skyDomeOrigin, 10*1000, skyDomeMaterial).N("Sky dome")

	animationStartIndex := 0
	animationEndIndex := amountAnimationFrames - 1

	cameraStartAngle := util.DegToRad(-90)
	lightStartAngle := util.DegToRad(-45)

	for frameIndex := animationStartIndex; frameIndex <= animationEndIndex; frameIndex++ {
		animationProgress := float64(frameIndex) / float64(amountAnimationFrames)
		angle := animationProgress * util.DegToRad(360*0.75)

		lamp := scene.NewSphere(&vec3.T{0.75 * size * math.Cos(lightStartAngle+angle), 400, 0.75 * size * math.Sin(lightStartAngle+angle)}, 200.0, scene.NewMaterial().E(color.White, 12, true))

		cameraOrigin := vec3.T{size * math.Cos(cameraStartAngle), size * 0.75, size * math.Sin(cameraStartAngle)}
		focusDistance := (&vec3.T{0, landscape.Bounds.SizeY() / 2, 0}).Sub(&cameraOrigin).Length()
		viewPoint := vec3.T{0, landscape.Bounds.SizeY() / 2, 0}
		camera := scene.NewCamera(&cameraOrigin, &viewPoint, amountSamples, magnification).A(apertureSize, nil).F(focusDistance)

		scn := scene.NewSceneNode().FS(landscape, groundDisc).S(lamp, skyDome)

		frame := scene.NewFrame(animation.AnimationName, frameIndex, camera, scn)

		animation.AddFrame(frame)
	}

	filename := fmt.Sprintf("scene/%s.render.zip", animation.AnimationName)
	err := renderfile.WriteRenderFile(filename, animation)
	if err != nil {
		panic(err)
	}
}
