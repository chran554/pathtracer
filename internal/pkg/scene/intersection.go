package scene

import (
	"math"

	"github.com/ungerik/go3d/float64/vec3"
)

func negative(t1 float64) bool {
	return math.Signbit(t1)
}

/*
func GetLinePlaneIntersectionPoint(line *Ray, plane *Plane) (*vec3.T, bool) {
	WarningNone := 0
	WarningNoIntersect := 1
	WarningIntersectBehind := 2

	warning := WarningNone

	m := plane.Normal[0]*(plane.Origin[0]-line.Origin[0]) +
		plane.Normal[1]*(plane.Origin[1]-line.Origin[1]) +
		plane.Normal[2]*(plane.Origin[2]-line.Origin[2])

	n := plane.Normal[0]*line.Heading[0] + plane.Normal[1]*line.Heading[1] + plane.Normal[2]*line.Heading[2]

	t := float64(0)

	if n != 0.0 {
		t = m / n
	} else {
		warning = WarningNoIntersect
	}

	if t < 0.0 {
		warning = WarningIntersectBehind
	}

	if warning == WarningNone {
		intersectionPoint := vec3.T{
			line.Origin[0] + t*line.Heading[0],
			line.Origin[1] + t*line.Heading[1],
			line.Origin[2] + t*line.Heading[2],
		}

		return &intersectionPoint, true
	}

	return &vec3.T{0, 0, 0}, false
}
*/

// GetLinePlaneIntersectionPoint2 gets the intersection point of a line with a plane
// http://paulbourke.net/geometry/pointlineplane/   ("Intersection of a plane and a line")
func GetLinePlaneIntersectionPoint2(line *Ray, plane *Plane) (*vec3.T, bool) {
	WarningNone := 0
	WarningNoIntersect := 1
	WarningIntersectBehind := 2

	warning := WarningNone

	l := vec3.Sub(plane.Origin, line.Origin)
	m := vec3.Dot(plane.Normal, &l)
	n := vec3.Dot(plane.Normal, line.Heading)

	t := 0.0

	if n != 0.0 {
		t = m / n
	} else {
		warning = WarningNoIntersect
	}

	if t < 0.0 {
		warning = WarningIntersectBehind
	}

	if warning == WarningNone {
		//lineOffset := line.Heading.Scaled(t)
		//intersectionPoint := vec3.Add(line.Origin, &lineOffset)
		intersectionPoint := line.point(t)
		return intersectionPoint, true
	}

	return &vec3.T{0, 0, 0}, false
}

func BoundsIntersection(line *Ray, bounds *Bounds) (intersection bool) {
	return BoundingBoxIntersection2(line, bounds)
}

// FacetIntersection2 intersects a ray with either side of a triangle, including its boundary.
// line supplies the origin and a heading of any nonzero length.
// facet supplies the triangle vertices and shading normals.
// intersection reports whether the triangle was hit at or ahead of the ray origin.
// intersectionPoint is the world-space hit point, or nil on a miss.
// intersectionNormal is the shading normal, or nil on a miss.
// vertexWeights holds the barycentric weights in facet vertex order, or nil on a miss.
func FacetIntersection2(line *Ray, facet *Facet) (intersection bool, intersectionPoint *vec3.T, intersectionNormal *vec3.T, vertexWeights *vec3.T) {
	projection, ok := newTriangleProjection(line.Heading)
	if ok {
		if hit := projection.intersect(line, facet); hit != nil {
			return true, &hit.point, &hit.normal, &hit.weights
		}
	}
	return false, nil, nil, nil
}

// triangleProjection aligns a ray with its dominant axis for two-dimensional edge tests.
// See Woop, Benthin and Wald, “Watertight Ray/Triangle Intersection” (https://jcgt.org/published/0002/01/05/).
type triangleProjection struct {
	xAxis, yAxis int     // xAxis and yAxis index the projected plane.
	depthAxis    int     // depthAxis indexes the largest absolute heading component.
	dx, dy, dz   float64 // dx, dy and dz are heading components in projected axis order.
}

// newTriangleProjection prepares the projection shared by triangles tested against one ray.
// heading is the ray direction in world space.
// The projection maps the ray to the origin in two dimensions.
// The boolean is false for a zero heading.
func newTriangleProjection(heading *vec3.T) (triangleProjection, bool) {
	depthAxis := 0
	if math.Abs(heading[1]) > math.Abs(heading[depthAxis]) {
		depthAxis = 1
	}
	if math.Abs(heading[2]) > math.Abs(heading[depthAxis]) {
		depthAxis = 2
	}
	depth := heading[depthAxis]
	if depth == 0 {
		return triangleProjection{}, false
	}

	xAxis, yAxis := (depthAxis+1)%3, (depthAxis+2)%3
	dx, dy := heading[xAxis], heading[yAxis]
	if math.Abs(depth) < 0.5 || math.Abs(depth) > 1 {
		// A power of two preserves component ratios and keeps the projection at scene scale.
		_, exponent := math.Frexp(depth)
		dx, dy, depth = math.Ldexp(dx, -exponent), math.Ldexp(dy, -exponent), math.Ldexp(depth, -exponent)
	}
	return triangleProjection{xAxis, yAxis, depthAxis, dx, dy, depth}, true
}

// project expresses a vertex relative to the ray in sheared coordinates.
// vertex is the world-space vertex.
// origin is the ray origin.
// x and y locate the vertex in the projected plane.
func (p *triangleProjection) project(vertex, origin *vec3.T) (x, y float64) {
	depth := vertex[p.depthAxis] - origin[p.depthAxis]
	// Keep the shear multiplied by dz. An on-ray vertex then has identical products on each side.
	x = float64((vertex[p.xAxis]-origin[p.xAxis])*p.dz) - float64(depth*p.dx)
	y = float64((vertex[p.yAxis]-origin[p.yAxis])*p.dz) - float64(depth*p.dy)
	return x, y
}

// signedArea returns the signed double area spanned by two planar vectors.
// ax and ay locate the first endpoint relative to the origin.
// bx and by locate the second endpoint relative to the origin.
func signedArea(ax, ay, bx, by float64) float64 {
	// Round both products before subtraction so reversing an edge gives the opposite sign.
	axby, aybx := float64(ax*by), float64(ay*bx)
	if axby == aybx {
		// Recover the rounding errors when equal products could hide a narrow triangle.
		return math.FMA(ax, by, -axby) - math.FMA(ay, bx, -aybx)
	}
	return axby - aybx
}

// triangleHit holds the three vectors returned for an accepted hit.
type triangleHit struct {
	point   vec3.T // point is the world-space hit position.
	normal  vec3.T // normal is the shading normal.
	weights vec3.T // weights correspond to vertices A, B and C.
}

// intersect tests the projected triangle against the ray origin.
// ray is the ray used to prepare the projection.
// facet supplies the triangle and its shading normals.
// The result is nil for a miss.
func (p *triangleProjection) intersect(ray *Ray, facet *Facet) *triangleHit {
	a, b, c := facet.Vertices[0], facet.Vertices[1], facet.Vertices[2]
	ax, ay := p.project(a, ray.Origin)
	bx, by := p.project(b, ray.Origin)
	cx, cy := p.project(c, ray.Origin)

	// A point inside the triangle sees all three directed edges with the same sign.
	edgeBC := signedArea(bx, by, cx, cy)
	edgeCA := signedArea(cx, cy, ax, ay)
	edgeAB := signedArea(ax, ay, bx, by)
	if (edgeBC < 0 || edgeCA < 0 || edgeAB < 0) && (edgeBC > 0 || edgeCA > 0 || edgeAB > 0) {
		return nil
	}
	area := edgeBC + edgeCA + edgeAB
	if area == 0 || !(math.Abs(area) <= math.MaxFloat64) {
		return nil
	}

	// Rounding in the shear can give a collinear or edge-on triangle a small area.
	ab, ac := vec3.Sub(b, a), vec3.Sub(c, a)
	faceNormal := vec3.T{
		signedArea(ab[1], ab[2], ac[1], ac[2]),
		signedArea(ab[2], ab[0], ac[2], ac[0]),
		signedArea(ab[0], ab[1], ac[0], ac[1]),
	}
	normalDotHeading := vec3.Dot(&faceNormal, ray.Heading)
	if normalDotHeading == 0 {
		return nil
	}

	// Use the face plane for t to keep weight rounding out of the origin test.
	offset := vec3.Sub(a, ray.Origin)
	normalDotOffset := vec3.Dot(&faceNormal, &offset)
	if normalDotOffset != 0 && math.Signbit(normalDotOffset) != math.Signbit(normalDotHeading) {
		return nil
	}
	t := normalDotOffset / normalDotHeading
	if !(t <= math.MaxFloat64) {
		return nil
	}
	invArea := 1 / area
	weights := vec3.T{edgeBC * invArea, edgeCA * invArea, edgeAB * invArea}
	if math.IsInf(invArea, 0) {
		// A subnormal area can have finite weights even when its reciprocal overflows.
		weights = vec3.T{edgeBC / area, edgeCA / area, edgeAB / area}
	}
	return &triangleHit{
		point:   *ray.point(t),
		normal:  interpolateTriangleFacetNormal(facet, &weights),
		weights: weights,
	}
}

// interpolateTriangleFacetNormal interpolates intersection point normal from facet (triangle) vertex normals
func interpolateTriangleFacetNormal(facet *Facet, vertexWeights *vec3.T) vec3.T {
	normal := vec3.T{0, 0, 0}
	amountVertexNormals := len(facet.VertexNormals)
	if (amountVertexNormals > 0) && (amountVertexNormals <= len(vertexWeights)) {
		for i := range amountVertexNormals {
			weightedVertexNormal := facet.VertexNormals[i].Scaled(vertexWeights[i])
			normal.Add(&weightedVertexNormal)
		}
		normal.Normalize()
	} else {
		normal = *facet.Normal
	}
	return normal
}

func FacetStructureIntersection(line *Ray, facetStructure *FacetStructure, parentMaterial *Material) (intersection bool, intersectionFacet *Facet, intersectionPoint *vec3.T, intersectionNormal *vec3.T, intersectionFacetVertexWeights *vec3.T, intersectionMaterial *Material) {
	if facetStructure.IgnoreBounds || BoundsIntersection(line, facetStructure.Bounds) {
		var closestIntersectionDistance = math.MaxFloat64

		currentMaterial := parentMaterial
		if facetStructure.Material != nil {
			currentMaterial = facetStructure.Material
		}

		if len(facetStructure.Facets) > 0 {
			projection, ok := newTriangleProjection(line.Heading)
			if !ok {
				return
			}
			for _, facet := range facetStructure.Facets {
				hit := projection.intersect(line, facet)
				if hit == nil {
					continue
				}
				distance := vec3.Distance(line.Origin, &hit.point)
				if distance < closestIntersectionDistance {
					intersection = true
					intersectionFacet = facet
					intersectionPoint = &hit.point
					intersectionNormal = &hit.normal
					intersectionFacetVertexWeights = &hit.weights
					intersectionMaterial = currentMaterial
					closestIntersectionDistance = distance
				}
			}
		}

		for _, facetSubStructure := range facetStructure.FacetStructures {
			subStructureIntersection, subStructureIntersectionFacet, subStructureIntersectionPoint, subStructureIntersectionNormal, subStructureIntersectionFacetVertexWeights, subStructureIntersectionMaterial := FacetStructureIntersection(line, facetSubStructure, currentMaterial)

			if subStructureIntersection {
				tempIntersectionDistance := vec3.Distance(line.Origin, subStructureIntersectionPoint)

				if tempIntersectionDistance < closestIntersectionDistance {
					intersection = subStructureIntersection
					intersectionFacet = subStructureIntersectionFacet
					intersectionPoint = subStructureIntersectionPoint
					intersectionNormal = subStructureIntersectionNormal
					intersectionFacetVertexWeights = subStructureIntersectionFacetVertexWeights
					intersectionMaterial = subStructureIntersectionMaterial
					closestIntersectionDistance = tempIntersectionDistance
				}
			}
		}
	}

	return intersection, intersectionFacet, intersectionPoint, intersectionNormal, intersectionFacetVertexWeights, intersectionMaterial
}

// SphereIntersection finds the closest ray intersection point (in positive direction from ray origin point) with sphere.
func SphereIntersection(line *Ray, sphere *Sphere) (intersectionPoint *vec3.T, intersected bool) {
	WarningNone := 0
	WarningNoIntersection := 1
	WarningInside := 2
	WarningBehind := 3
	WarningOn := 4

	warning := WarningNone

	t3 := float64(0)

	m := line.Heading[0]*(line.Origin[0]-sphere.Origin[0]) +
		line.Heading[1]*(line.Origin[1]-sphere.Origin[1]) +
		line.Heading[2]*(line.Origin[2]-sphere.Origin[2])

	n := line.Heading[0]*line.Heading[0] +
		line.Heading[1]*line.Heading[1] +
		line.Heading[2]*line.Heading[2]

	o2 := sphere.Radius*sphere.Radius + float64(2)*((line.Origin[0]*sphere.Origin[0])+(line.Origin[1]*sphere.Origin[1])+(line.Origin[2]*sphere.Origin[2]))

	o3 := (line.Origin[0]*line.Origin[0] + line.Origin[1]*line.Origin[1] + line.Origin[2]*line.Origin[2]) +
		(sphere.Origin[0]*sphere.Origin[0] + sphere.Origin[1]*sphere.Origin[1] + sphere.Origin[2]*sphere.Origin[2])

	o1 := o2 - o3
	p := m / n

	q := p*p + o1/n

	if q < 0.0 {
		// if (q < 0.0) there is no real root in calculation and therefore no intersection with Sphere
		warning = WarningNoIntersection

	} else {
		t1 := float64(0)
		t2 := float64(0)

		if q >= 0.0 {
			root := math.Sqrt(q)
			t1 = -p + root
			t2 = -p - root

			t3 = t2
			if t1 < t2 {
				t3 = t1
			}
		}

		if (t1 == 0.0) || (t2 == 0.0) {
			warning = WarningOn

		} else if negative(t1) != negative(t2) {
			warning = WarningInside

			if negative(t1) {
				t3 = t2
			} else {
				t3 = t1
			}

		} else if negative(t1) && negative(t2) {
			warning = WarningBehind
		}
	}

	if (warning == WarningNone) || (warning == WarningOn) || (warning == WarningInside) {
		// Put in t3 into formula of line to get intersection point
		intersectionPoint = &vec3.T{
			line.Origin[0] + t3*line.Heading[0],
			line.Origin[1] + t3*line.Heading[1],
			line.Origin[2] + t3*line.Heading[2],
		}

		return intersectionPoint, true
	}

	return nil, false
}
