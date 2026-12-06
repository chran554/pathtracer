package scene

import (
	"github.com/ungerik/go3d/float64/mat3"
	"github.com/ungerik/go3d/float64/quaternion"
	"github.com/ungerik/go3d/float64/vec3"
)

// scalePoint applies an axis-aligned scale once to a shared scene point.
// point is the position to transform.
// pivot is the fixed point of the transformation.
// factors are the scale factors along the scene axes.
// scaledPoints tracks positions already transformed.
func scalePoint(point, pivot, factors *vec3.T, scaledPoints map[*vec3.T]struct{}) {
	if point == nil {
		return
	}
	if _, scaled := scaledPoints[point]; !scaled {
		offset := point.Subed(pivot)
		*point = *offset.Mul(factors).Add(pivot)
		scaledPoints[point] = struct{}{}
	}
}

// rotatePoint rotates a shared scene point around a pivot in left-handed coordinates.
// point is the position to rotate.
// pivot is the center of rotation.
// rotation is the rotation matrix in right-handed coordinates.
// rotatedPoints tracks positions already rotated.
func rotatePoint(point, pivot *vec3.T, rotation mat3.T, rotatedPoints map[*vec3.T]struct{}) {
	if point == nil {
		return
	}
	if _, rotated := rotatedPoints[point]; !rotated {
		offset := point.Subed(pivot)
		rotateVector(&offset, rotation)
		*point = *offset.Add(pivot)
		rotatedPoints[point] = struct{}{}
	}
}

// rotatePointByQuaternion rotates a shared scene point about an arbitrary axis.
// point is the position to rotate.
// pivot is the center of rotation.
// rotation is the axis-angle rotation expressed as a unit quaternion.
// rotatedPoints tracks positions already rotated.
func rotatePointByQuaternion(point, pivot *vec3.T, rotation quaternion.T, rotatedPoints map[*vec3.T]struct{}) {
	if point == nil {
		return
	}
	if _, rotated := rotatedPoints[point]; !rotated {
		offset := point.Subed(pivot)
		rotation.RotateVec3(&offset)
		*point = *offset.Add(pivot)
		rotatedPoints[point] = struct{}{}
	}
}
