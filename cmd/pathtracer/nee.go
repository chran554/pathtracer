package main

import (
	"fmt"
	"math"
	"pathtracer/internal/pkg/scene"

	"github.com/ungerik/go3d/float64/vec3"
)

// unitSphereCone describes the solid angle cone on a unit sphere.
// The cone cuts out a cap on the unit sphere of directions centered at that point.
// Its solid angle is 2π times the cap height in steradians, so equal steps in height
// cover equal solid angles. Sampling height and azimuth uniformly samples the cone uniformly.
// See Physically Based Rendering, 4th ed., §A.5.4, “Sampling Within a Cone”.
// https://pbr-book.org/4ed/Sampling_Algorithms/Sampling_Multidimensional_Functions
type unitSphereCone struct {
	axis   vec3.T  // axis is the unit direction toward the sphere center, arbitrary for the full sphere.
	height float64 // height is the height of the cone cap formed on the unit sphere. The axial distance from the cap's rim plane to its pole, 1 - cos(half-angle) on the unit sphere, in [0, 2].
}

// targetCone finds the angular extent of a bounding sphere from a shading point.
// point is the world-space intersection before the geometric ray offset.
// neeTarget is a finite bounding sphere with positive radius.
// The result covers the full sphere inside and the inward hemisphere on its boundary.
//
// For an exterior point, the tangent ray gives sin(half-angle) = radius / distance.
// See Physically Based Rendering, 4th ed., Eq. (6.4) and Fig. 6.5.
// https://pbr-book.org/4ed/Shapes/Spheres
func targetCone(point *vec3.T, neeTarget *scene.NEEBoundingSphere) unitSphereCone {
	offset := neeTarget.Origin.Subed(point)
	distance := offset.Length()
	if distance < neeTarget.Radius {
		return unitSphereCone{axis: vec3.UnitZ, height: 2}
	}

	axis := vec3.T{offset[0] / distance, offset[1] / distance, offset[2] / distance}
	sine := neeTarget.Radius / distance
	cosine := math.Sqrt((1 - sine) * (1 + sine))

	// Since (1 - cosine)(1 + cosine) = sine², the cap height is sine² / (1 + cosine).
	// For a distant target, cosine can round to 1 and make 1 - cosine zero.
	// Using the radius-to-distance ratio in the numerator preserves the small cap height.
	return unitSphereCone{axis: axis, height: sine * sine / (1 + cosine)}
}

// sample returns a uniformly distributed unit direction in the cone.
// axialDraw is uniform in [0,1) and selects the cosine of the polar angle.
// azimuthDraw is uniform in [0,1) and selects the azimuth.
// The result is a unit world-space heading.
//
// Physically Based Rendering, 4th ed., §A.5.4 derives uniform cone sampling.
// In cap-height form, cos(θ) = 1 - axialDraw × height and φ = 2π × azimuthDraw.
// https://pbr-book.org/4ed/Sampling_Algorithms/Sampling_Multidimensional_Functions
func (cone unitSphereCone) sample(axialDraw, azimuthDraw float64) vec3.T {
	height := axialDraw * cone.height
	sine := math.Sqrt(height * (2 - height))
	sinPhi, cosPhi := math.Sincos(2 * math.Pi * azimuthDraw)
	tangent, bitangent := shadingBasis(&cone.axis)
	heading := cone.axis.Scaled(1 - height)
	for i := range heading {
		heading[i] += sine * (cosPhi*tangent[i] + sinPhi*bitangent[i])
	}
	heading.Normalize()
	return heading
}

// contains reports whether a unit direction lies in the target cone.
// heading is the world-space direction from the shading point.
// The result includes directions tangent to the sphere.
//
// The dot-product test follows DirectionCone's Inside function in Physically Based
// Rendering, 4th ed. For narrow cones, the equivalent chord test uses the unit-vector
// identity |heading - axis|² = 2(1 - heading·axis), with a rim value of 2 × height.
// https://pbr-book.org/4ed/Geometry_and_Transformations/Spherical_Geometry
func (cone unitSphereCone) contains(heading *vec3.T) bool {
	if cone.height == 2 {
		return true
	}
	if cone.height >= 0.5 {
		return vec3.Dot(&cone.axis, heading) >= 1-cone.height
	}
	// The chord length resolves narrow cones even when their cosines round to one.
	chord := heading.Subed(&cone.axis)
	return chord.LengthSqr() <= 2*cone.height
}

// targetMixturePDF evaluates the uniform mixture of all target proposals.
// point is the original world-space bounce point.
// neeTargets contains all eligible bounding spheres.
// heading is the unit direction to evaluate.
// The result is a probability density per unit solid angle.
//
// splitDiffuseSample picks one of N targets uniformly, then draws a heading from its cone.
// MIS needs the density of that heading under the whole guided sampler. Any cone that
// contains the heading could have produced it, so each contributes its selection probability
// (1/N) times its directional density 1/(2π × height).
//
// For example, if the only two targets have identical cones with density p at the heading,
// the mixture density is p/2 + p/2 = p. Either target produces the same distribution.
//
// See “Mixture Densities” in Ray Tracing: The Rest of Your Life.
// https://raytracing.github.io/books/RayTracingTheRestOfYourLife.html#mixturedensities
func targetMixturePDF(point *vec3.T, neeTargets []*scene.NEEBoundingSphere, heading *vec3.T) float64 {
	var pdf float64
	probabilityPerAzimuth := 1 / (2 * math.Pi * float64(len(neeTargets)))
	for _, neeTarget := range neeTargets {
		cone := targetCone(point, neeTarget)
		if cone.contains(heading) {
			pdf += probabilityPerAzimuth / cone.height
		}
	}
	return pdf
}

// diffuseMISFactors returns the cosine-sampled and guided throughput factors for one direction.
// cosinePDF is the conditional diffuse density per unit solid angle.
// guidePDF is the target mixture density per unit solid angle.
// cosineFactor is the cosine proposal's power-heuristic weight.
// guideFactor is the guide's power-heuristic weight times cosinePDF/guidePDF.
//
// With one draw per proposal and exponent 2, the weight for density p against q
// is p² / (p² + q²). See Physically Based Rendering, 4th ed., Eq. (2.15).
// https://pbr-book.org/4ed/Monte_Carlo_Integration/Improving_Efficiency
func diffuseMISFactors(cosinePDF, guidePDF float64) (cosineFactor, guideFactor float64) {
	if cosinePDF <= 0 {
		return 0, 0
	}
	// Scale by the larger PDF before squaring to avoid overflow for distant targets.
	if guidePDF > cosinePDF {
		ratio := cosinePDF / guidePDF
		denominator := 1 + ratio*ratio
		return ratio * ratio / denominator, ratio / denominator
	}
	ratio := guidePDF / cosinePDF
	denominator := 1 + ratio*ratio
	return 1 / denominator, ratio / denominator
}

// splitDiffuseSample weights an ordinary diffuse sample and draws its guided companion.
// ordinary is the cosine sample from the selected diffuse branch and may have been clipped.
// point is the world-space intersection before the geometric offset.
// neeTargets contains the nonempty list of eligible bounding spheres.
// base contains the linear RGB surface albedo.
// geometric is the unit incident-facing geometric normal.
// shading is the unit incident-facing shading normal.
// incoming is the ray direction toward the surface.
// roughness is the perceptual coating roughness at this hit.
// incident is the refractive index on the incident side.
// transmitted is the refractive index on the substrate side.
// random supplies independent uniform draws in [0,1).
// The first result contains the MIS-weighted ordinary bounce.
// The second result contains the MIS-weighted guided bounce, or zero when clipped.
//
// This applies the two-sample estimator in Physically Based Rendering, 4th ed.,
// Eq. (2.13). One direction comes from cosine sampling and one from the target
// mixture. Both weights use the full mixture density at their respective directions.
// https://pbr-book.org/4ed/Monte_Carlo_Integration/Improving_Efficiency
func splitDiffuseSample(ordinary surfaceSample, point *vec3.T, neeTargets []*scene.NEEBoundingSphere,
	base [3]float64, geometric, shading, incoming *vec3.T,
	roughness, incident, transmitted float64, random func() float64) (surfaceSample, surfaceSample) {

	view := incoming.Inverted()
	if ordinary.heading != nil {
		_, cosinePDF := evaluateDiffuse(geometric, shading, &view, ordinary.heading)
		guidePDF := targetMixturePDF(point, neeTargets, ordinary.heading)
		factor, _ := diffuseMISFactors(cosinePDF, guidePDF)
		for channel := range ordinary.weight {
			ordinary.weight[channel] *= factor
		}
	}

	targetIndex := min(int(random()*float64(len(neeTargets))), len(neeTargets)-1)
	cone := targetCone(point, neeTargets[targetIndex])
	heading := cone.sample(random(), random())
	_, cosinePDF := evaluateDiffuse(geometric, shading, &view, &heading)
	if cosinePDF == 0 {
		return ordinary, surfaceSample{}
	}

	guidePDF := targetMixturePDF(point, neeTargets, &heading)
	_, factor := diffuseMISFactors(cosinePDF, guidePDF)
	incomingFresnel := FresnelDielectric(vec3.Dot(shading, &view), incident, transmitted)
	specularProbability := opaqueReflectionProbability(incomingFresnel, surfaceUnit(roughness), incident, transmitted)
	for channel := range base {
		base[channel] = surfaceUnit(base[channel])
	}
	return ordinary, coatedDiffuseSample(base, shading, &heading, incident, transmitted, incomingFresnel, specularProbability, factor)
}

// collectNEETargets validates and collects the authored targets before scene subdivision.
// root contains the frame's scene tree in world coordinates.
// The result contains one entry per active target attachment in traversal order.
func collectNEETargets(root *scene.SceneNode) ([]*scene.NEEBoundingSphere, error) {
	var targets []*scene.NEEBoundingSphere
	add := func(target *scene.NEEBoundingSphere) error {
		if target == nil {
			return nil
		}
		if target.Origin == nil {
			return fmt.Errorf("NEEBoundingSphere requires an origin")
		}
		for _, coordinate := range target.Origin {
			if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) {
				return fmt.Errorf("NEEBoundingSphere origin must be finite")
			}
		}
		if !(target.Radius >= 0) || math.IsInf(target.Radius, 0) {
			return fmt.Errorf("NEEBoundingSphere radius must be finite and nonnegative")
		}
		if target.Radius > 0 {
			targets = append(targets, target)
		}
		return nil
	}

	var visitMesh func(*scene.FacetStructure) error
	visitMesh = func(mesh *scene.FacetStructure) error {
		if err := add(mesh.NEEBoundingSphere); err != nil {
			return fmt.Errorf("mesh %q: %w", mesh.Name, err)
		}
		for i, child := range mesh.FacetStructures {
			if err := visitMesh(child); err != nil {
				return fmt.Errorf("FacetStructures[%d]: %w", i, err)
			}
		}
		return nil
	}

	var visitNode func(*scene.SceneNode) error
	visitNode = func(node *scene.SceneNode) error {
		if err := add(node.NEEBoundingSphere); err != nil {
			return err
		}
		for i, mesh := range node.FacetStructures {
			if err := visitMesh(mesh); err != nil {
				return fmt.Errorf("FacetStructures[%d]: %w", i, err)
			}
		}
		for i, child := range node.ChildNodes {
			if err := visitNode(child); err != nil {
				return fmt.Errorf("ChildNodes[%d]: %w", i, err)
			}
		}
		return nil
	}

	if err := visitNode(root); err != nil {
		return nil, fmt.Errorf("SceneNode: %w", err)
	}
	return targets, nil
}
