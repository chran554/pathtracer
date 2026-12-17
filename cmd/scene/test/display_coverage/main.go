package main

import (
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/floatimage"
	"pathtracer/internal/pkg/obj"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

const sceneName = "display_coverage"

const imageWidth = 384
const imageHeight = 256

const magnification = 2.5
const amountSamples = 1024 * 4
const maxRayDepth = 10

const lampEmission = 20
const ambientFillEmission = 6

func main() {
	room := obj.NewCornellBox(&vec3.T{96, 60, 100}, true, lampEmission)
	room.GetFirstMaterialByName("Left").C(color.NewColor(0.28, 0.42, 0.68))
	room.GetFirstMaterialByName("Right").C(color.NewColor(0.68, 0.32, 0.22))

	// A compact ceiling light behind the panel casts its shadow onto the foreground floor.
	lamp := room.GetFirstObjectByName("Lamp")
	lampCenter := lamp.Bounds.Center()
	lamp.Scale(lampCenter, &vec3.T{0.30, 1, 0.22})
	lamp.Translate(&vec3.T{8, 0, 12})
	lamp.CreateNEEBoundingSphere()

	// A broad, dimmer light in the open front reveals the color of the sphere through the panel.
	fill := obj.NewSquareFacetStructure(obj.SquareTypeXYPlane, nil, true)
	fill.Name = "Front fill"
	fill.Scale(&vec3.Zero, &vec3.T{36, 20, 1})
	fill.Translate(&vec3.T{-25, 54, -58})
	fill.Material = scene.NewMaterial().N("Fill light").E(color.White, ambientFillEmission, true)
	fill.CreateNEEBoundingSphere()

	// Stretch a single layer of facets across the view. The ramp has short fully open
	// and fully covered ends with a linear transition between them.
	panel := obj.NewSquareFacetStructure(obj.SquareTypeXYPlane, nil, false)
	panel.Name = "Coverage panel"
	panelCorner := vec3.T{-25, 12, -15}
	panelSize := vec3.T{50, 23, 1}
	panel.Scale(&vec3.Zero, &panelSize)
	panel.Translate(&panelCorner)

	inset := 2.0

	mask := scene.NewTextureReferenceOrPanic("cmd/scene/test/display_coverage/coverage.png", scene.TextureTypeCoverage).I(floatimage.InterpolationNearestNeighbor)
	maskInset := vec3.T{inset, inset, 0}
	maskCorner := panelCorner.Added(&maskInset)
	maskSize := panelSize.Added(maskInset.Scale(-inset))

	panel.Material = scene.NewMaterial().N("Matte ivory").
		C(color.NewColor(0.92, 0.85, 0.67)).
		PP(mask, &maskCorner, vec3.T{maskSize[0], 0, 0}, vec3.T{0, maskSize[1] - 6, 0})
	panel.Material.Projections[0].RepeatU = false
	panel.Material.Projections[0].RepeatV = false

	maskImagePanel := obj.NewSquareFacetStructure(obj.SquareTypeXYPlane, nil, false)
	maskImagePanel.Name = "mask image panel"
	maskImagePanelSize := vec3.T{panelSize[0] - 2*inset, 4, 1}
	maskImagePanelCorner := vec3.T{panelCorner[0] + inset, panelCorner[1] + panelSize[1] - maskImagePanelSize[1] - inset, panelCorner[2] - 0.00001}
	maskImagePanel.Scale(&vec3.Zero, &maskImagePanelSize)
	maskImagePanel.Translate(&maskImagePanelCorner)

	maskImage := scene.NewTextureReferenceOrPanic("cmd/scene/test/display_coverage/coverage.png", scene.TextureTypeAlbedo).I(floatimage.InterpolationNearestNeighbor)

	maskImagePanel.Material = scene.NewMaterial().N("mask image").
		C(color.NewColor(0.92, 0.95, 0.92)).
		PP(maskImage, &maskImagePanelCorner, vec3.T{maskImagePanelSize[0], 0, 0}, vec3.T{0, maskImagePanelCorner[1], 0})
	maskImagePanel.Material.Projections[0].RepeatU = false
	maskImagePanel.Material.Projections[0].RepeatV = false

	// The saturated sphere extends above the panel so its unobstructed color is visible.
	sphereMaterial := scene.NewMaterial().N("Turquoise").C(color.NewColor(0.015, 0.63, 0.48))
	sphere := scene.NewSphere(&vec3.T{0, 20, 12}, 20, sphereMaterial)

	world := scene.NewSceneNode().
		FS(room, panel, maskImagePanel, fill).S(sphere)

	camera := scene.NewCamera(&vec3.T{0, 38, -105}, &vec3.T{0, 12, -5}, amountSamples, magnification).V(415).D(maxRayDepth)
	animation := scene.NewAnimation(sceneName, imageWidth, imageHeight, magnification, false, false)
	animation.AddFrame(scene.NewFrame(sceneName, -1, camera, world))

	if err := renderfile.WriteRenderFile("scene/"+sceneName+".render.zip", animation); err != nil {
		panic(err)
	}
}
