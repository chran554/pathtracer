package main

import "C"
import (
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/floatimage"
	"pathtracer/internal/pkg/renderfile"
	"pathtracer/internal/pkg/rendermonitor"
	"pathtracer/internal/pkg/renderpass"
	"pathtracer/internal/pkg/scene"
	"pathtracer/internal/pkg/util"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ungerik/go3d/float64/mat3"
	"github.com/ungerik/go3d/float64/vec2"

	progressbar2 "github.com/schollz/progressbar/v3"
	"github.com/ungerik/go3d/float64/vec3"
)

const (
	epsilonDistance = 0.0001
	//epsilonDistance = 0.000001
)

var (
	debugPixel = struct{ x, y int }{x: -1, y: -1} // No debug
	// debugPixel = struct{ x, y int }{x: 200, y: 200}
)

type IntersectionInformation struct {
	intersection                  bool
	intersectionPoint             *vec3.T
	shortestDistance              float64
	material                      *scene.Material
	normalAtIntersection          *vec3.T
	tangentAtIntersection         *vec3.T
	perturbedNormalAtIntersection *vec3.T
	intersectedFacet              *scene.Facet
	intersectedFacetVertexWeights *vec3.T
	intersectedSphere             *scene.Sphere
}

type RenderFrameInformation struct {
	frameIndex          int
	animationFrameCount int
	imageFilename       string
	renderAlgorithm     scene.RenderType
	imageWidth          int
	imageHeight         int

	amountFacets  int
	amountSpheres int

	samplesPerPixel   int
	maxRecursionDepth int

	renderStartTime time.Time
	renderEndTime   time.Time
}

func NewRenderFrameInformation(scene *scene.SceneNode, animation *scene.Animation, frame *scene.Frame) RenderFrameInformation {
	return RenderFrameInformation{
		// frameIndex:          frameIndex,
		animationFrameCount: len(animation.Frames),
		imageFilename:       frame.Filename,
		renderAlgorithm:     frame.Camera.RenderType,
		imageWidth:          animation.Width,
		imageHeight:         animation.Height,
		amountFacets:        scene.GetAmountFacets(),
		amountSpheres:       scene.GetAmountSpheres(),
		samplesPerPixel:     frame.Camera.Samples,
		maxRecursionDepth:   frame.Camera.RecursionDepth,
		// renderStartTime:     time.Now(),
		// renderEndTime:       time.Time{},
		// renderDuration:      0,
	}
}

func NewIntersectionInformation() *IntersectionInformation {
	return &IntersectionInformation{
		intersection:                  false,           // Intersection occurred? True/false
		intersectionPoint:             nil,             // Point of intersection
		shortestDistance:              math.MaxFloat64, // At what distance from start point of fired ray
		material:                      nil,             // The material of the closest object that was intersected
		normalAtIntersection:          nil,             // The normal of the object that was intersected, at intersection point
		intersectedFacet:              nil,
		intersectedFacetVertexWeights: nil,
		intersectedSphere:             nil,
	}
}

func main() {
	enableRenderMonitor := flag.Bool("renderMonitor", false, "Send per-pixel render progress over UDP to 127.0.0.1:5050")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: pathtracer [--renderMonitor] <animation filename>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	animationFilename := flag.Arg(0)

	if _, err := os.Stat(animationFilename); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "File %q does not exist.\n", animationFilename)
		os.Exit(1)
	}

	startTimestamp := time.Now()

	animation, err := renderfile.ReadRenderFile(animationFilename)
	if err != nil {
		panic(err)
	}

	fmt.Println("-----------------------------------------------")
	fmt.Println("Animation file: ", animationFilename)
	fmt.Println("Animation name: ", animation.AnimationName)
	fmt.Println("Amount frames:  ", len(animation.Frames))
	fmt.Println()

	var renderMonitor *rendermonitor.RenderMonitor
	if *enableRenderMonitor {
		renderMonitor = rendermonitor.NewRenderMonitor()
		defer renderMonitor.Close()
	}

	startRenderTimestamp := time.Now()

	for frameIndex, frame := range animation.Frames {
		frameInformation := NewRenderFrameInformation(frame.SceneNode, animation, frame)
		frameInformation.frameIndex = frameIndex

		neeTargets, err := collectNEETargets(frame.SceneNode)
		if err != nil {
			panic(fmt.Errorf("frame %d %q: %w", frameIndex, frame.Filename, err))
		}

		frameInformation.renderStartTime = time.Now()

		if renderMonitor != nil {
			renderMonitor.Initialize(animation.AnimationName, frame.Filename, animation.Width, animation.Height)
			time.Sleep(50 * time.Millisecond)
		}

		fmt.Println(frameInformationPreRenderText(frameInformation))

		fmt.Println()
		fmt.Println("Initialize scene...")
		initializeScene(frame.SceneNode)

		renderedPixelData := floatimage.NewFloatImage(animation.AnimationName, animation.Width, animation.Height)
		renderedPixelData.Fill(color.NewColorRGBA(0, 0, 0, 0))

		fmt.Println(frameInformationProgressSummary(frameInformation, startRenderTimestamp))
		if err := render(frame, animation.Width, animation.Height, renderedPixelData, renderMonitor, neeTargets); err != nil {
			panic(err)
		}

		fmt.Println("Releasing resources...")
		deInitializeScene(frame.SceneNode)
		frame.SceneNode = nil
		neeTargets = nil

		frameInformation.renderEndTime = time.Now()
		fmt.Println()
		fmt.Println(frameInformationPostRenderText(frameInformation))

		writeRenderedImage(animation, frame, renderedPixelData, frameInformation)
	}

	fmt.Printf("Total execution time (for %d frames): %s\n", len(animation.Frames), time.Since(startTimestamp))
}

func frameInformationProgressSummary(frameInformation RenderFrameInformation, startRenderTimestamp time.Time) string {
	animationProgressText := fmt.Sprintf("animation progress, before rendering frame, %.2f%%", (float64(frameInformation.frameIndex)/float64(frameInformation.animationFrameCount))*100.0)
	animationEstimatedRemainingTimeText := ""
	if frameInformation.frameIndex > 0 {
		totalFrameRenderTime := time.Since(startRenderTimestamp)
		averageFrameRenderTime := float64(totalFrameRenderTime) / float64(frameInformation.frameIndex)
		animationEstimatedRemainingTime := time.Duration(int64(averageFrameRenderTime * float64(frameInformation.animationFrameCount-(frameInformation.frameIndex))))
		animationEstimatedRemainingTimeString := animationEstimatedRemainingTime.Round(time.Minute).String()
		animationEstimatedRemainingTimeText = fmt.Sprintf(" with %s to go", animationEstimatedRemainingTimeString)
	}

	if frameInformation.animationFrameCount > 1 {
		return fmt.Sprintf("Rendering %s, frame %d of %d  (%s%s)...\n", frameInformation.imageFilename, frameInformation.frameIndex+1, frameInformation.animationFrameCount, animationProgressText, animationEstimatedRemainingTimeText)
	} else {
		return fmt.Sprintf("Rendering %s (single frame)...\n", frameInformation.imageFilename)
	}
}

func frameInformationPostRenderText(frameInformation RenderFrameInformation) string {
	stringBuilder := strings.Builder{}
	renderDuration := frameInformation.renderEndTime.Sub(frameInformation.renderStartTime)
	renderDuration.Round(time.Minute)
	stringBuilder.WriteString(fmt.Sprintf("Render date:           %s\n", frameInformation.renderStartTime.Format("2006-01-02")))
	stringBuilder.WriteString(fmt.Sprintf("Render duration:       %s\n", renderDuration))

	return stringBuilder.String()
}

func frameInformationPreRenderText(frameInformation RenderFrameInformation) string {
	stringBuilder := strings.Builder{}

	unevenWidth := (frameInformation.imageWidth%2) == 1 || (frameInformation.imageHeight%2) == 1
	mp4CreationWarning := ""
	if unevenWidth && (frameInformation.animationFrameCount > 1) {
		mp4CreationWarning = " (uneven width or height, no animation can be made)"
	}

	progress := float64(frameInformation.frameIndex+1) / float64(frameInformation.animationFrameCount)
	stringBuilder.WriteString("-----------------------------------------------\n")
	stringBuilder.WriteString("\n")
	stringBuilder.WriteString(fmt.Sprintf("Frame number:          %d of %d   (animation progress %.2f%%)\n", frameInformation.frameIndex+1, frameInformation.animationFrameCount, progress*100.0))
	stringBuilder.WriteString(fmt.Sprintf("Frame image file:      %s\n", frameInformation.imageFilename))
	stringBuilder.WriteString("\n")
	stringBuilder.WriteString(fmt.Sprintf("Render algorithm:      %s\n", frameInformation.renderAlgorithm))
	stringBuilder.WriteString(fmt.Sprintf("Image size:            %dx%d %s\n", frameInformation.imageWidth, frameInformation.imageHeight, mp4CreationWarning))
	stringBuilder.WriteString(fmt.Sprintf("Amount samples/pixel:  %s\n", util.FormatInt(frameInformation.samplesPerPixel)))
	stringBuilder.WriteString(fmt.Sprintf("Max recursion depth:   %d\n", frameInformation.maxRecursionDepth))
	stringBuilder.WriteString("\n")
	if frameInformation.amountFacets > 0 {
		stringBuilder.WriteString(fmt.Sprintf("Amount facets:         %s\n", util.FormatInt(frameInformation.amountFacets)))
	}
	if frameInformation.amountSpheres > 0 {
		stringBuilder.WriteString(fmt.Sprintf("Amount spheres:        %s\n", util.FormatInt(frameInformation.amountSpheres)))
	}

	return stringBuilder.String()
}

func writeRenderedImage(animation *scene.Animation, frame *scene.Frame, renderedPixelData *floatimage.FloatImage, frameInformation RenderFrameInformation) {
	animationDirectory := filepath.Join(".", "rendered", animation.AnimationName)

	animationFrameFilename := filepath.Join(animationDirectory, frame.Filename+".png")
	err := os.MkdirAll(animationDirectory, os.ModePerm)
	if err != nil {
		panic("could not write text information for frame \"" + frameInformation.imageFilename + "\":" + err.Error())
	}
	floatimage.WritePngImage(animationFrameFilename, renderedPixelData)

	var frameInfoText string
	if animation.WriteExrImageFile || animation.WriteImageInfoFile {
		frameInfoText = frameInformationPreRenderText(frameInformation) + "\n" + frameInformationPostRenderText(frameInformation)
	}

	if animation.WriteExrImageFile {
		filename := filepath.Join(animationDirectory, frame.Filename+".exr")
		metadata := &floatimage.EXRMetaData{
			CaptureTime: frameInformation.renderEndTime,
			Comments:    frameInfoText,
			Owner:       "Pathtracer",
		}
		if err := floatimage.WriteEXRImage(filename, renderedPixelData, frameInformation.samplesPerPixel, metadata); err != nil {
			panic(fmt.Errorf("could not write EXR image %q: %w", filename, err))
		}
	}

	if animation.WriteRawImageFile {
		animationFrameRawFilename := filepath.Join(animationDirectory, frame.Filename+".praw")
		floatimage.WriteRawImage(animationFrameRawFilename, renderedPixelData)
	}

	if animation.WriteImageInfoFile {
		frameInfoTextFilename := filepath.Join(animationDirectory, frame.Filename+".txt")
		err = os.WriteFile(frameInfoTextFilename, []byte(frameInfoText), 0644)
		if err != nil {
			panic("could not write text information for frame \"" + frameInformation.imageFilename + "\":" + err.Error())
		}
	}
}

func initializeScene(scn *scene.SceneNode) {
	scn.UpdateBounds()
	_initializeScene(scn)
}

func _initializeScene(scene *scene.SceneNode) {
	// fmt.Printf("Scene: %+v\n", scene)

	spheres := scene.GetSpheres()
	if len(spheres) < 10 {
		for _, sphere := range spheres {
			sphere.Initialize()
		}
	} else {
		subSceneNodeStructures := subdivideSpheres(spheres)

		if len(subSceneNodeStructures) > 1 {
			scene.ChildNodes = append(scene.ChildNodes, subSceneNodeStructures...)
			scene.Spheres = nil
		}
	}

	facetStructures := scene.GetFacetStructures()

	for _, facetStructure := range facetStructures {
		facetStructure.SplitMultiPointFacets()
	}

	// Subdivide facet structure for performance
	for _, facetStructure := range facetStructures {
		facetStructure.SubdivideFacetStructure(15, 0)
	}

	// Initialize facet structures (calculate bounds etc)
	for _, facetStructure := range facetStructures {
		facetStructure.Initialize()
	}

	for _, sceneNode := range scene.ChildNodes {
		initializeScene(sceneNode)
	}
}

func subdivideSpheres(spheres []*scene.Sphere) []*scene.SceneNode {
	bounds := scene.NewBounds()
	for _, sphere := range spheres {
		bounds.AddBounds(sphere.Bounds())
	}

	center := bounds.Center()
	subSceneNodeStructures := make([]*scene.SceneNode, 8)

	for _, sphere := range spheres {
		substructureIndex := 0

		if sphere.Origin[0] >= center[0] {
			substructureIndex |= 0b001
		}
		if sphere.Origin[1] >= center[1] {
			substructureIndex |= 0b010
		}
		if sphere.Origin[2] >= center[2] {
			substructureIndex |= 0b100
		}

		if subSceneNodeStructures[substructureIndex] == nil {
			subSceneNodeStructures[substructureIndex] = &scene.SceneNode{}
		}

		//fmt.Printf("Substructure: %d   Center: %+v   Bounds:%+v\n", substructureIndex, center, bounds)

		subSceneNodeStructures[substructureIndex].Spheres = append(subSceneNodeStructures[substructureIndex].Spheres, sphere)
	}

	for i := 0; i < len(subSceneNodeStructures); {
		if subSceneNodeStructures[i] == nil {
			subSceneNodeStructures = append(subSceneNodeStructures[:i], subSceneNodeStructures[i+1:]...)
		} else {
			i++
		}
	}

	// for i := 0; i < len(subSceneNodeStructures); i++ {
	// 	fmt.Printf("Substructure %d (of %d) has %d spheres (total amount spheres %d).\n", i+1, len(subSceneNodeStructures), len(subSceneNodeStructures[i].Spheres), len(spheres))
	// }

	return subSceneNodeStructures
}

func deInitializeScene(scene *scene.SceneNode) {
	scene.Clear()

	spheres := scene.GetSpheres()

	for _, sphere := range spheres {
		if sphere.Material != nil {
			for _, projection := range sphere.Material.Projections {
				projection.ClearProjection()
			}
		}
	}
}

func render(frame *scene.Frame, width int, height int, renderedPixelData *floatimage.FloatImage, rm *rendermonitor.RenderMonitor, neeTargets []*scene.NEEBoundingSphere) error {
	initialMedia, err := frame.InitialMediumStack()
	if err != nil {
		return fmt.Errorf("frame %q: %w", frame.Filename, err)
	}
	camera, scn := frame.Camera, frame.SceneNode
	// Initialize the lazy camera transform before workers start sharing it.
	camera.GetCameraCoordinateSystem()
	var wg sync.WaitGroup

	amountSamples := camera.Samples

	progressbar := progressbar2.NewOptions(width*height*amountSamples+1+1, // Stay on 99% until all worker threads are done
		progressbar2.OptionFullWidth(),
		progressbar2.OptionClearOnFinish(),
		progressbar2.OptionSetRenderBlankState(true),
		progressbar2.OptionSetPredictTime(true),
		progressbar2.OptionEnableColorCodes(true),
		progressbar2.OptionSetDescription("Render progress"),
	)

	progressbar.Add(1) // Indicate start

	pixelCounter := &atomic.Int64{}

	renderPasses := renderpass.CreateRenderPasses(20)
	for _, renderPass := range renderPasses.RenderPasses {
		for y := 0; (y + renderPass.Dy) < height; y += renderPasses.MaxPixelHeight {
			wg.Add(1)
			go parallelPixelRendering(renderedPixelData, camera, scn, initialMedia, neeTargets, width, height, y, renderPass, renderPasses.MaxPixelWidth, amountSamples, &wg, pixelCounter, progressbar, rm)
		}
		wg.Wait()
	}

	wg.Wait()

	progressbar.Add(1) // Indicate end, final step to 100% in progress bar
	//progressbar.Clear()

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			renderedPixelData.GetPixel(x, y).Divide(float32(amountSamples))
		}
	}
	return nil
}

func parallelPixelRendering(renderedPixelData *floatimage.FloatImage, camera *scene.Camera, scn *scene.SceneNode, initialMedia []*scene.Material, neeTargets []*scene.NEEBoundingSphere, width int, height int, y int, renderPass renderpass.RenderPass, maxPixelWidth int, amountSamples int, wg *sync.WaitGroup, pixelCounter *atomic.Int64, progressbar *progressbar2.ProgressBar, rm *rendermonitor.RenderMonitor) {
	defer wg.Done()

	// Debug ray at a specific pixel
	if debugPixel.y == y && debugPixel.x >= 0 && debugPixel.y >= 0 {
		fmt.Printf("debugging at pixel (%d, %d)...\n", debugPixel.x, debugPixel.y)

		cameraRay := scene.CreateCameraRay(debugPixel.x, debugPixel.y, width, height, camera, 1)
		col := traceCameraPath(cameraRay, camera, scn, initialMedia, neeTargets)
		fmt.Printf("Debug pixel %+v has color: %+v\n", debugPixel, col)
	}

	for x := 0; (x + renderPass.Dx) < width; x += maxPixelWidth {
		for sampleIndex := 0; sampleIndex < amountSamples; sampleIndex++ {
			cameraRay := scene.CreateCameraRay(x+renderPass.Dx, y+renderPass.Dy, width, height, camera, sampleIndex)
			col := traceCameraPath(cameraRay, camera, scn, initialMedia, neeTargets)
			renderedPixelData.GetPixel(x+renderPass.Dx, y+renderPass.Dy).ChannelAdd(col)

			progressbar.Add(1)
		}

		if rm != nil {
			pixelColor := renderedPixelData.GetPixel(x+renderPass.Dx, y+renderPass.Dy)
			progress := float64(pixelCounter.Add(1)) / float64(width*height)
			rm.SetPixel(x+renderPass.Dx, y+renderPass.Dy, renderPass.PaintWidth, renderPass.PaintHeight, pixelColor, amountSamples, progress)
		}
	}
}

// FresnelDielectric computes the Fresnel reflectance for a dielectric interface.
// cosI: cosine of the incident angle (should be positive).
// nI:   refractive index of incident medium.
// nT:   refractive index of transmitted medium.
// Returns reflectance F in [0,1].
func FresnelDielectric(cosI, nI, nT float64) float64 {
	// Clamp cosI to [-1, 1]
	if cosI < -1 {
		cosI = -1
	} else if cosI > 1 {
		cosI = 1
	}

	// Equal indices have no optical boundary, including at grazing incidence.
	if nI == nT {
		return 0
	}

	// A negative cosine describes incidence from the opposite side.
	if cosI < 0 {
		// swap indices
		nI, nT = nT, nI
		cosI = math.Abs(cosI)
	}

	// Compute sin^2(theta_t) using Snell's law
	eta := nI / nT
	sinT2 := eta * eta * (1.0 - cosI*cosI)

	// Handle total internal reflection
	if sinT2 > 1.0 {
		return 1.0
	}

	// Fused arithmetic can leave a tiny negative remainder at the critical angle.
	cosT := math.Sqrt(max(0.0, 1.0-sinT2))

	rsNum := nI*cosI - nT*cosT
	rsDen := nI*cosI + nT*cosT
	rs := rsNum / rsDen

	rpNum := nT*cosI - nI*cosT
	rpDen := nT*cosI + nI*cosT
	rp := rpNum / rpDen

	F := 0.5 * (rs*rs + rp*rp)
	return F
}

// FresnelSchlickApproximation computes an approximation of the Fresnel reflectance for a dielectric interface.
// cosI: cosine of the incident angle (should be positive).
// nI:   refractive index of incident medium.
// nT:   refractive index of transmitted medium.
// Returns reflectance F in [0,1].
func FresnelSchlickApproximation(cosI, nI, nT float64) float64 {
	r0 := (nI - nT) / (nI + nT)
	r0 *= r0

	// Compact return
	// return r0 + (1-r0)*math.Pow(1-cosI, 5)

	// Efficient return with expanded Pow(k, 5), where k=1-cosI
	x := 1 - cosI
	x2 := x * x
	xToThePowerOf5 := x2 * x2 * x
	return r0 + (1-r0)*xToThePowerOf5
}

// Beer returns linear RGB transmittance exp(-sigma_a * distance) through a
// homogeneous, absorbing medium. Absorption is in inverse scene units; alpha
// is ignored. Nil or zero absorption transmits all light. Negative coefficients
// and distances are treated as zero so they cannot amplify radiance.
// https://pbr-book.org/4ed/Volume_Scattering/Transmittance
func Beer(absorption *color.Color, distance float64) *color.Color {
	if absorption == nil || distance <= 0 {
		return color.White
	}

	beerTransmittance := func(coefficient float64) float64 {
		if coefficient <= 0 {
			return 1 // Also avoid 0 * infinity for an unbounded, nonabsorbing channel.
		}
		return math.Exp(-coefficient * distance)
	}

	return color.NewColor(
		beerTransmittance(float64(absorption.R)),
		beerTransmittance(float64(absorption.G)),
		beerTransmittance(float64(absorption.B)),
	)
}

func getRandomHemisphereVector(hemisphereHeading *vec3.T) *vec3.T {
	var vector vec3.T

	for continueLoop := true; continueLoop; continueLoop = vector.LengthSqr() > 1.0 {
		vector = vec3.T{
			rand.Float64()*2.0 - 1.0,
			rand.Float64()*2.0 - 1.0,
			rand.Float64()*2.0 - 1.0,
		}
	}

	// Check with dot product (really just sign check)
	// if created random vector has an angle < 90 deg to the heading vector.
	// Math: dot_product = a·b / (|a|*|b|) ; thus only the dot part will change the sign of dot product
	inHemisphere := (vector[0]*hemisphereHeading[0] + vector[1]*hemisphereHeading[1] + vector[2]*hemisphereHeading[2]) >= 0
	if !inHemisphere {
		// If the created vector is not pointing in the hemisphere direction the just flip it around
		vector.Invert()
	}

	vector.Normalize()

	return &vector
}

func tracePath(ray *scene.Ray, camera *scene.Camera, scn *scene.SceneNode, currentDepth int, rayContexts []*scene.Material) *color.Color {
	return tracePathSampled(ray, camera, scn, currentDepth, rayContexts, rand.Float64)
}

// tracePathSampled carries the random stream through recursion for reproducible transport tests.
func tracePathSampled(ray *scene.Ray, camera *scene.Camera, scn *scene.SceneNode, currentDepth int, rayContexts []*scene.Material, random func() float64) *color.Color {
	return tracePathSampledWithNeeTargets(ray, camera, scn, currentDepth, rayContexts, random, nil)
}

// tracePathSampledWithNeeTargets traces path radiance with optional diffuse directional guidance.
// ray is the ray to intersect in world space.
// camera supplies the render mode and maximum scene bounce depth.
// scn is the root of the scene hierarchy.
// currentDepth counts scene bounces from the camera.
// rayContexts contains enclosing media in order from outermost to innermost.
// random supplies independent uniform draws in [0,1).
// neeTargets contains frame targets for the ordinary path, or nil on a guided path.
// The result is the linear radiance and hit alpha along the ray.
func tracePathSampledWithNeeTargets(ray *scene.Ray, camera *scene.Camera, scn *scene.SceneNode, currentDepth int, rayContexts []*scene.Material, random func() float64, neeTargets []*scene.NEEBoundingSphere) *color.Color {
	outgoingRadiance := color.NewColorRGBA(0, 0, 0, 0)

	if currentDepth > camera.RecursionDepth {
		return outgoingRadiance
	}

	ii := NewIntersectionInformation() // Information on the closest intersection

	var sceneNodeStack scene.SceneNodeStack
	sceneNodeStack.Push(scn) // Put the root scene node initially onto the scene node stack

	for !sceneNodeStack.IsEmpty() {
		currentSceneNode, _ := sceneNodeStack.Pop()

		traverseCurrentSceneNode := (currentSceneNode.Bounds == nil) || scene.BoundingBoxIntersection1(ray, currentSceneNode.Bounds)
		if traverseCurrentSceneNode {

			if currentSceneNode.HasChildNodes() {
				sceneNodeStack.PushAll(currentSceneNode.GetChildNodes())
			}

			for _, sphere := range currentSceneNode.GetSpheres() {
				processSphereIntersection(ray, sphere, ii)
			}

			for _, facetStructure := range currentSceneNode.GetFacetStructures() {
				processFacetStructureIntersection(ray, facetStructure, ii)
			}

		}
	}

	if ii.intersection {
		if ii.material == nil {
			ii.material = scene.NewMaterial() // Default material is rough white dielectric.
		}

		if mask := textureColorAtHit(ii, scene.TextureTypeCoverage); mask != nil {
			coverage := surfaceUnit(mask.ChannelAverage())
			noHitDecision := coverage == 0 || ((coverage < 1) && (random() >= coverage))

			if noHitDecision {
				// Step past the hole along the same ray, remaining in the incident medium.
				offset := ray.Heading.Normalized()
				offset.Scale(epsilonDistance)
				origin := ii.intersectionPoint.Added(&offset)
				continuation := scene.Ray{Origin: &origin, Heading: ray.Heading}

				// Capture extinction before a later boundary can change the medium stack.
				var transmittance *color.Color
				if camera.RenderType == scene.Pathtracing {
					if medium := rayContexts[len(rayContexts)-1]; medium.Absorption != nil {
						transmittance = Beer(medium.Absorption, vec3.Distance(ray.Origin, &origin))
					}
				}

				const depthIncrement = 1
				radiance := tracePathSampledWithNeeTargets(&continuation, camera, scn, currentDepth+depthIncrement, rayContexts, random, neeTargets)
				if transmittance != nil {
					radiance.ChannelMultiply(transmittance)
				}

				return radiance
			}
		}

		albedo, transparency := albedoAndTransparency(ii)

		if camera.RenderType == scene.Raycasting || camera.RenderType == "" {
			incomingRayInverted := ray.Heading.Inverted()
			cosineIncomingRayAndNormal := util.Cosine(ii.normalAtIntersection, &incomingRayInverted)

			outgoingRadiance = &color.Color{
				R: albedo.R * float32(cosineIncomingRayAndNormal),
				G: albedo.G * float32(cosineIncomingRayAndNormal),
				B: albedo.B * float32(cosineIncomingRayAndNormal),
				A: 1.0,
			}

		} else if camera.RenderType == scene.Pathtracing {
			// Capture the medium of origin -> hit before transmission changes the stack.
			// The hit material describes the boundary, not necessarily this segment.
			incidentMedium := rayContexts[len(rayContexts)-1]

			if !ii.material.RayTerminator {
				geometricNormal, shadingNormal, isIngoingRay := orientSurfaceNormals(ii, ray.Heading)
				roughness := roughnessValue(ii)
				metallicness := metallicnessValue(ii)
				base := surfaceBaseColor(albedo)
				incidentIndex, transmittedIndex := boundaryRefractionIndices(ii.material, rayContexts, isIngoingRay)

				outgoingRadiance.A = 1 // Record the hit even if both proposals are clipped.
				ordinary := sampleSurface(ii.material, roughness, metallicness, transparency, base, &geometricNormal, &shadingNormal, ray.Heading, incidentIndex, transmittedIndex, random)
				if ordinary.bounce == diffuseBounce && len(neeTargets) > 0 && currentDepth < camera.RecursionDepth {
					var guided surfaceSample
					ordinary, guided = splitDiffuseSample(ordinary, ii.intersectionPoint, neeTargets, base, &geometricNormal, &shadingNormal, ray.Heading, roughness, incidentIndex, transmittedIndex, random)
					if guided.heading != nil {
						// A secondary path may cross several nested media. Give it its own stack.
						addBounceRadiance(outgoingRadiance, guided, ii.intersectionPoint, &geometricNormal, camera, scn, currentDepth, slices.Clone(rayContexts), random, nil)
					}
				}

				if ordinary.bounce == transmissionBounce && ordinary.heading != nil && ii.material.SolidObject && ii.material.RefractionIndex > 0 {
					if isIngoingRay {
						rayContexts = append(rayContexts, ii.material)
					} else if len(rayContexts) > 1 {
						rayContexts = rayContexts[:len(rayContexts)-1]
					}
				}
				if ordinary.heading != nil {
					addBounceRadiance(outgoingRadiance, ordinary, ii.intersectionPoint, &geometricNormal, camera, scn, currentDepth, rayContexts, random, neeTargets)
				}
			}

			if emission := ii.material.Emission; emission != nil {
				emissionStrength := emission.A * albedo.A
				outgoingRadiance.R += emission.R * albedo.R * emissionStrength
				outgoingRadiance.G += emission.G * albedo.G * emissionStrength
				outgoingRadiance.B += emission.B * albedo.B * emissionStrength
				outgoingRadiance.A = 1.0
			}

			if incidentMedium.Absorption != nil {
				// All radiance from the hit, including emission and reflected paths,
				// travels this segment. shortestDistance is a world-space length.
				transmittance := Beer(incidentMedium.Absorption, ii.shortestDistance)
				outgoingRadiance.R *= transmittance.R
				outgoingRadiance.G *= transmittance.G
				outgoingRadiance.B *= transmittance.B
			}
		}
	}

	return outgoingRadiance
}

// addBounceRadiance traces a continuation and adds its weighted incoming RGB radiance.
// result receives the weighted RGB contribution.
// sample contains a valid outgoing direction and RGB throughput.
// point is the world-space intersection before the geometric offset.
// geometric is the unit geometric normal facing the incident ray.
// camera supplies the rendering mode and bounce depth limit.
// scn is the scene containing the continuation.
// currentDepth is the depth of the surface launching the continuation.
// rayContexts contains the media traversed by the outgoing ray.
// random supplies independent uniform draws in [0,1).
// neeTargets are the frame targets available to subsequent diffuse bounces.
func addBounceRadiance(result *color.Color, sample surfaceSample, point, normal *vec3.T, camera *scene.Camera, scn *scene.SceneNode, currentDepth int, rayContexts []*scene.Material, random func() float64, neeTargets []*scene.NEEBoundingSphere) {
	sample.heading.Normalize()
	offset := normal.Scaled(epsilonDistance)
	if util.CosineNegative(sample.heading, normal) {
		offset.Invert()
	}
	origin := point.Added(&offset)
	ray := scene.Ray{Origin: &origin, Heading: sample.heading}
	incoming := tracePathSampledWithNeeTargets(&ray, camera, scn, currentDepth+1, rayContexts, random, neeTargets)
	result.R += incoming.R * float32(sample.weight[0])
	result.G += incoming.G * float32(sample.weight[1])
	result.B += incoming.B * float32(sample.weight[2])
}

func metallicnessValue(ii *IntersectionInformation) float64 {
	m := -1.0

	if ii.material.Projections != nil {
		metallicnessColor := ii.material.ProjectionColor(ii.intersectionPoint, scene.TextureTypeMetallicness)
		if metallicnessColor != nil {
			m = metallicnessColor.ChannelAverage()
		}
	}

	if m == -1 {
		return ii.material.Metallicness
	}

	return ii.material.Metallicness * m
}

func roughnessValue(ii *IntersectionInformation) float64 {
	r := -1.0

	if ii.material.Projections != nil {
		roughnessColor := ii.material.ProjectionColor(ii.intersectionPoint, scene.TextureTypeRoughness)
		if roughnessColor != nil {
			r = roughnessColor.ChannelAverage()
		}
	}

	if r == -1 {
		return ii.material.Roughness
	}

	return ii.material.Roughness * r
}

// textureColorAtHit prefers facet UVs and falls back to the material's projections of the same type.
func textureColorAtHit(ii *IntersectionInformation, kind scene.TextureType) *color.Color {
	if ii.intersectedFacet != nil && ii.intersectedFacetVertexWeights != nil {
		texture := ii.intersectedFacet.GetTextureByType(kind)
		if texture != nil && texture.Texture.Image != nil {
			if uv := interpolateTriangleTextureCoordinate(texture, ii.intersectedFacetVertexWeights); uv != nil {
				return texture.Texture.GetInterpolatedPixel(uv[0], 1-uv[1])
			}
		}
	}

	return ii.material.ProjectionColor(ii.intersectionPoint, kind)
}

func albedoAndTransparency(ii *IntersectionInformation) (*color.Color, float64) {
	baseColor := ii.material.Color
	if baseColor == nil {
		baseColor = color.White
	}

	baseColorTransparency := toTransparency(surfaceUnit(float64(baseColor.A)))

	albedo := baseColor
	albedoTransparency := 0.0
	if textureColor := textureColorAtHit(ii, scene.TextureTypeAlbedo); textureColor != nil {
		// For texture Over base, 1 - outAlpha = (1 - textureAlpha) * (1 - baseAlpha).
		albedoTransparency = toTransparency(float64(textureColor.A))

		// Texture alpha controls RGB tint strength. Emission uses the base alpha.
		albedo = &color.Color{
			R: baseColor.R * (1 - (1-textureColor.R)*textureColor.A),
			G: baseColor.G * (1 - (1-textureColor.G)*textureColor.A),
			B: baseColor.B * (1 - (1-textureColor.B)*textureColor.A),
			A: baseColor.A,
		}
	}

	transparency := toTransparency(
		toOpacity(baseColorTransparency) *
			toOpacity(albedoTransparency) *
			toOpacity(surfaceUnit(ii.material.Transparency)))

	transparencyTexture := 0.0
	if toOpacity(transparency) > 0.0 {
		if mask := textureColorAtHit(ii, scene.TextureTypeTransparency); mask != nil {
			transparencyTexture = surfaceUnit(mask.ChannelAverage())
		}
	}
	transparency = toTransparency(toOpacity(transparencyTexture) * toOpacity(transparency))

	return albedo, transparency
}

func toTransparency(opacity float64) float64 {
	return 1 - opacity
}

func toOpacity(transparency float64) float64 {
	return 1 - transparency
}

func processFacetStructureIntersection(ray *scene.Ray, facetStructure *scene.FacetStructure, ii *IntersectionInformation) {
	tmpIntersection, tmpIntersectionFacet, tmpIntersectionPoint, tmpIntersectionNormal, tmpIntersectionFacetVertexWeights, tmpMaterial := scene.FacetStructureIntersection(ray, facetStructure, nil)

	if tmpIntersection {
		distance := vec3.Distance(ray.Origin, tmpIntersectionPoint)
		if distance < ii.shortestDistance && distance > epsilonDistance {
			ii.perturbedNormalAtIntersection = nil      // Discard the previous hit's normal map.
			ii.shortestDistance = distance              // Save the shortest intersection distance
			ii.intersection = tmpIntersection           // Set to true, there has been an intersection
			ii.intersectionPoint = tmpIntersectionPoint // Save the intersection point of the closest intersection
			ii.material = tmpMaterial
			ii.normalAtIntersection = tmpIntersectionNormal // Should be normalized from initialization
			ii.intersectedFacetVertexWeights = tmpIntersectionFacetVertexWeights

			if ii.material == nil {
				ii.material = scene.NewMaterial() // If, for some erroneous reason, there is an intersection without any material, use default (diffuse white).
				fmt.Printf("Warning: Could not find any material for intersection point on facet structure '%s' ('%s').\n", facetStructure.Name, facetStructure.SubstructureName)
			} else {
				accumulatedPerturbedNormal := &vec3.T{}
				objectNormal := ii.normalAtIntersection
				objectIntersectionPoint := ii.intersectionPoint
				for _, projection := range ii.material.ProjectionsOfType(scene.TextureTypeNormalMap) {
					// Sequentially apply normal perturbation to the object normal and use the new perturbed normal as the object normal for next perturbation
					// Beware that this can cause the perturbed normal to be bent very close or below the object surface!
					perturbedNormal := perturbedFacetProjectionNormal(objectIntersectionPoint, objectNormal, projection)
					objectNormal = perturbedNormal
					accumulatedPerturbedNormal = objectNormal
				}
				if !accumulatedPerturbedNormal.IsZeroEps(0.00001) {
					ii.perturbedNormalAtIntersection = accumulatedPerturbedNormal.Normalize()
				}

				// TODO: Add check if the perturbed normal is below object surface/intersection horizon and, if that is the case, mirror the perturbed normal in the intersection point surface/horizon plane (maybe with an extra small raised epsilon angle to the original object surface normal).
			}

			if vec3.Dot(ii.normalAtIntersection, tmpIntersectionFacet.Normal) < 0 {
				//normalAngle := vec3.Angle(ii.normalAtIntersection, tmpIntersectionFacet.Normal)
				//fmt.Println("Illegal facet inter normal angle (interpolated normal and normal) (in degrees): ", util.RadToDeg(normalAngle))
			}

			ii.intersectedFacet = tmpIntersectionFacet
			ii.intersectedSphere = nil
		}
	}
}

func processSphereIntersection(ray *scene.Ray, sphere *scene.Sphere, ii *IntersectionInformation) {
	tempIntersectionPoint, tempIntersection := scene.SphereIntersection(ray, sphere)

	if tempIntersection {
		distance := vec3.Distance(ray.Origin, tempIntersectionPoint)

		if distance < ii.shortestDistance && distance > epsilonDistance {
			ii.perturbedNormalAtIntersection = nil       // Discard the previous hit's normal map.
			ii.intersection = tempIntersection           // Set to true, there has been an intersection
			ii.intersectionPoint = tempIntersectionPoint // Save the intersection point of the closest intersection
			ii.shortestDistance = distance               // Save the shortest intersection distance
			ii.material = sphere.Material

			ii.normalAtIntersection = sphere.Normal(ii.intersectionPoint)

			if ii.material != nil {
				accumulatedPerturbedNormal := &vec3.T{}
				objectNormal := ii.normalAtIntersection
				objectIntersectionPoint := ii.intersectionPoint
				for _, projection := range ii.material.ProjectionsOfType(scene.TextureTypeNormalMap) {
					// Sequentially apply normal perturbation to the object normal and use the new perturbed normal as the object normal for next perturbation
					// Beware that this can cause the perturbed normal to be bent very close or below the object surface!
					perturbedNormal := perturbedSphereProjectionNormal(objectIntersectionPoint, objectNormal, projection)
					objectNormal = perturbedNormal
					accumulatedPerturbedNormal = objectNormal
				}
				if !accumulatedPerturbedNormal.IsZero() {
					ii.perturbedNormalAtIntersection = accumulatedPerturbedNormal.Normalize()
				}

				// TODO: Add check if the perturbed normal is below object surface/intersection horizon and, if that is the case, mirror the perturbed normal in the intersection point surface/horizon plane (maybe with an extra small raised epsilon angle to the original object surface normal).
			}

			ii.intersectedFacet = nil
			ii.intersectedSphere = sphere

			// Flip normal if it is pointing away from the incoming ray
			//if vectorCosinePositive(normalAtIntersection, ray.Heading) {
			//	normalAtIntersection.Invert()
			//}
		}
	}
}

// perturbedFacetProjectionNormal calculates the perturbed normal (by normal map texture) for a facet intersection point and normal.
func perturbedFacetProjectionNormal(objectIntersectionPoint *vec3.T, objectNormal *vec3.T, projection *scene.ImageProjection) (perturbedNormal *vec3.T) {
	mapNormal := projection.GetNormal(objectIntersectionPoint)

	if mapNormal == nil {
		return objectNormal
	}

	if projection.Texture.Strength != 1.0 {
		mapNormal.Mul(&vec3.T{projection.Texture.Strength, projection.Texture.Strength, 1.0}).Normalize()
	}

	// TBN base vectors (T tangent, B bitangent, N normal)
	var T, B, N vec3.T

	// Construct TBN base vectors (tangent, bitangent, normal)
	N = *objectNormal
	N.Normalize()           // Needed?
	N[1], N[2] = N[2], N[1] // Convert to a right-handed coordinate system

	// U is the projection vector that define the textures projected increasing x direction.
	T = *projection.U       // Should really be a setting of a temporary U rather than T, but T is set immediately for efficiency as it should have U as the default value.
	T[1], T[2] = T[2], T[1] // Convert to a right-handed coordinate system

	// Make T orthogonal to N (and B)
	B = vec3.Cross(&N, &T)
	B.Normalize()
	T = vec3.Cross(&B, &N)
	T.Normalize()

	baseTBN := mat3.T{T, B, N}
	perturbedNormal_ := baseTBN.MulVec3(mapNormal)
	perturbedNormal = &perturbedNormal_
	perturbedNormal[1], perturbedNormal[2] = perturbedNormal[2], perturbedNormal[1] // Convert to a left-handed coordinate system

	perturbedNormal.Normalize()

	return perturbedNormal
}

func perturbedSphereProjectionNormal(objectIntersectionPoint *vec3.T, objectNormal *vec3.T, projection *scene.ImageProjection) (perturbedNormal *vec3.T) {
	// Find the tangent of an intersection point on a sphere
	// https://computergraphics.stackexchange.com/questions/5498/compute-sphere-tangent-for-normal-mapping

	mapNormal := projection.GetNormal(objectIntersectionPoint)

	if mapNormal == nil {
		return objectNormal
	}

	if projection.Texture.Strength != 1.0 {
		mapNormal.Mul(&vec3.T{projection.Texture.Strength, projection.Texture.Strength, 1.0}).Normalize()
	}

	// TBN base vectors (T tangent, B bitangent, N normal)
	var T, B, N vec3.T

	// Construct TBN base vectors (tangent, bitangent, normal)
	N = *objectNormal
	N.Normalize()           // Needed?
	N[1], N[2] = N[2], N[1] // Convert to a right-handed coordinate system

	B = *projection.V       // Should really be a setting of a temporary V rather than T, but T is set immediately for efficiency as it should have V as the default value.
	B[1], B[2] = B[2], B[1] // Convert to a right-handed coordinate system

	// Make T orthogonal to N (and B)
	T = vec3.Cross(&B, &N)
	T.Normalize()
	B = vec3.Cross(&N, &T)
	B.Normalize()

	baseTBN := mat3.T{T, B, N}
	perturbedNormal_ := baseTBN.MulVec3(mapNormal)
	perturbedNormal = &perturbedNormal_
	perturbedNormal[1], perturbedNormal[2] = perturbedNormal[2], perturbedNormal[1] // Convert to a left-handed coordinate system

	perturbedNormal.Normalize()

	return perturbedNormal
}

func getReflectionVector(normal *vec3.T, incomingVector *vec3.T) *vec3.T {
	tempV := normal.Scaled(2.0 * vec3.Dot(normal, incomingVector))
	reflectionVector := incomingVector.Subed(&tempV)
	return &reflectionVector
}

// getRefractionVector according to
// https://graphics.stanford.edu/courses/cs148-10-summer/docs/2006--degreve--reflection_refraction.pdf
func getRefractionVector(normal *vec3.T, incomingVector *vec3.T, leavingRefractionIndex float64, enteringRefractionIndex float64) (outgoingVector *vec3.T, totalInternalReflection bool) {
	if leavingRefractionIndex == enteringRefractionIndex {
		// Avoid cancellation at grazing incidence and do not alias the incoming ray.
		heading := *incomingVector
		return &heading, false
	}

	refractionRatio := leavingRefractionIndex / enteringRefractionIndex
	cosi := min(1.0, max(-1.0, -vec3.Dot(incomingVector, normal)))   // Clamp roundoff in unit-vector dot products, as FresnelDielectric does.
	sinlsqr := refractionRatio * refractionRatio * (1.0 - cosi*cosi) // Squared sinus for an angle between refraction (leaving) vector and inverted normal

	// If the incoming vector angle is too flat to the surface of an optically lighter material, then
	// total reflection occurs. (Like the mirror effect on the water surface when you are diving and looking up.)
	// Calculate the reflection vector instead.
	if sinlsqr > 1.0 {
		return getReflectionVector(normal, incomingVector), true
	}

	cosl := math.Sqrt(max(0.0, 1.0-sinlsqr)) // Clamp critical-angle roundoff consistently with FresnelDielectric.

	io := incomingVector.Scaled(refractionRatio)     // Incoming vector part of outgoing (refraction) vector
	no := normal.Scaled(refractionRatio*cosi - cosl) // Normal vector part of the outgoing (refraction) vector

	io.Add(&no)
	outgoingVector = &io

	return outgoingVector, false
}

// interpolateTriangleTextureCoordinate interpolates intersection point texture coordinate from facet (triangle) vertex texture coordinates
func interpolateTriangleTextureCoordinate(texture *scene.FacetTexture, vertexWeights *vec3.T) *vec2.T {
	if texture == nil {
		return nil
	}

	amountVertexTextureCoordinates := len(texture.Coordinates)
	if (amountVertexTextureCoordinates > 0) && (amountVertexTextureCoordinates <= len(vertexWeights)) {
		textureCoordinate := vec2.T{0, 0}

		for i := range amountVertexTextureCoordinates {
			weightedTextureCoordinate := texture.Coordinates[i].Scaled(vertexWeights[i])
			textureCoordinate.Add(&weightedTextureCoordinate)
		}
		return &textureCoordinate
	}

	return nil
}
