package obj

import (
	"fmt"
	"path/filepath"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/fileformat/wavefront"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

func NewLamppost(scale float64, emission float64) *scene.FacetStructure {
	lamppost := loadLamppost(scale)
	lamppost.ClearMaterials()

	lamppostMaterial := scene.NewMaterial().N("lamppost").
		C(color.NewColor(0.20, 0.10, 0.08)).
		M(0, 0.3)

	lamppost.Material = lamppostMaterial

	lamp0 := lamppost.GetFirstObjectBySubstructureName("lamp_0")
	lamp1 := lamppost.GetFirstObjectBySubstructureName("lamp_1")
	lamp2 := lamppost.GetFirstObjectBySubstructureName("lamp_2")
	lamp3 := lamppost.GetFirstObjectBySubstructureName("lamp_3")

	lamp0.CreateNEEBoundingSphere()
	lamp1.CreateNEEBoundingSphere()
	lamp2.CreateNEEBoundingSphere()
	lamp3.CreateNEEBoundingSphere()

	warmWhiteColor := color.KelvinTemperatureColor2(5000)
	lampMaterial := scene.NewMaterial().N("lamp_0").C(color.White).E(warmWhiteColor, emission, true)

	lamp0.Material = lampMaterial
	lamp1.Material = lampMaterial
	lamp2.Material = lampMaterial
	lamp3.Material = lampMaterial

	return lamppost
}

func loadLamppost(scale float64) *scene.FacetStructure {
	lamppost := wavefront.ReadFacetStructureOrPanic(filepath.Join(ObjFileDir, "lamppost.obj"))

	ymin := lamppost.Bounds.Ymin
	ymax := lamppost.Bounds.Ymax
	lamppost.Translate(&vec3.T{0.0, -ymin, 0.0})       // lamp post base touch the ground (xz-plane)
	lamppost.ScaleUniform(&vec3.Zero, 1.0/(ymax-ymin)) // resize to height == 1.0

	lamppost.ScaleUniform(&vec3.Zero, scale)

	fmt.Printf("Lamp post bounds: %+v\n", lamppost.Bounds)

	return lamppost
}
