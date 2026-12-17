package scene

import (
	"pathtracer/internal/pkg/color"
	"pathtracer/internal/pkg/floatimage"
)

type TextureType string

const (
	TextureTypeAlbedo            TextureType = "albedo"            // Tints the base color with RGB and supplies opacity through alpha.
	TextureTypeNormalMap         TextureType = "normalmap"         // Perturbs the shading normal (using the default OpenGL convention).
	TextureTypeNormalMap_OpenGL  TextureType = "normalmap-opengl"  // Perturbs the shading normal. Supplies a tangent-space normal with positive Y in the green channel.
	TextureTypeNormalMap_DirectX TextureType = "normalmap-directx" // Perturbs the shading normal. Supplies a tangent-space normal with negative Y in the green channel.
	TextureTypeRoughness         TextureType = "roughness"         // Scales material roughness by the mean RGB value.
	TextureTypeTransparency      TextureType = "transparency"      // Uses mean RGB to increase dielectric transmission.
	TextureTypeMetallicness      TextureType = "metallicness"      // Scales material metallicness by the mean RGB value.
	TextureTypeCoverage          TextureType = "coverage"          // Uses mean RGB as the hit probability on thin surfaces. Behavior on solids is undefined.
)

func (t TextureType) String() string { return string(t) }

type Texture struct {
	Image *floatimage.FloatImage
	Type  TextureType
	// operator      CompositionOperator
	Strength      float64
	Interpolation floatimage.Interpolation
}

func NewTexture(image *floatimage.FloatImage, textureType TextureType) *Texture {
	return &Texture{
		Image:         image,
		Type:          textureType,
		Strength:      1.0,
		Interpolation: floatimage.InterpolationNearestNeighbor,
	}
}

func NewTextureReferenceOrPanic(imagePath string, textureType TextureType) *Texture {
	image := floatimage.ReferenceOrPanic(imagePath)
	return NewTexture(image, textureType)
}

// S set the strength of the texture.
// It depends on the texture type whether "strength" is applicable or what aspect the parameter will control.
func (t *Texture) S(s float64) *Texture {
	t.Strength = s
	return t
}

// I set the interpolation mode of the texture.
func (t *Texture) I(i floatimage.Interpolation) *Texture {
	t.Interpolation = i
	return t
}

// GetInterpolatedPixel gets the interpolated pixel color at (x, y).
// x is width relative in range [0, 1).
// y is height relative in range [0, 1).
func (t *Texture) GetInterpolatedPixel(x float64, y float64) *color.Color {
	c := t.Image.GetInterpolatedPixelByNormalizedCoordinates(x, y, t.Interpolation)

	switch t.Type {
	case TextureTypeAlbedo:
		c.A = c.A * float32(t.Strength)

	case TextureTypeCoverage,
		TextureTypeRoughness,
		TextureTypeMetallicness,
		TextureTypeTransparency:
		c.Multiply(float32(t.Strength))
	}

	return c
}

// Copy is a shallow copy.
// The Texture.Image within this Texture is copied by reference.
func (t *Texture) Copy() *Texture {
	return &Texture{
		Image:         t.Image,
		Type:          t.Type,
		Strength:      t.Strength,
		Interpolation: t.Interpolation,
	}
}
