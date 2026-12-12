package color

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	White            = NewColorGrey(1)
	Black            = NewColorGrey(0)
	BlackTransparent = NewColorRGBA(0, 0, 0, 0)
	WhiteTransparent = NewColorRGBA(1, 1, 1, 0)
)

// Color is an RGBA color with an alpha channel.
// The RGB values are not premultiplied with the alpha value (i.e., this color is a float32 NRGBA implementation).
// All channels are of type float32 and have a value in the range [0, 1].
//
// Although the channel values can be set to values outside the specified range,
// any calculation or color model conversion may clamp a channel value outside the range to the nearest boundary for
// data type precision or calculation robustness.
type Color struct{ R, G, B, A float32 }

func NewColor(r, g, b float64) *Color {
	return NewColorRGBA(r, g, b, 1.0)
}

func NewColorRGBA(r, g, b, a float64) *Color {
	return &Color{R: float32(r), G: float32(g), B: float32(b), A: float32(a)}
}

// NewColorHSV create an RGB color from HSV values.
// It returns an opaque RGB color.
//
// h is hue in degrees (wrapped to [0, 360)).
// s is saturation in [0, 1].
// v is value in [0, 1].
//
// The conversion follows the standard six-sector algorithm described at
// https://en.wikipedia.org/wiki/HSL_and_HSV#HSV_to_RGB.
func NewColorHSV(h, s, v float64) *Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return NewColor(r+m, g+m, b+m)
}

// NewColorHSL creates an RGB from HSL values.
// It returns an opaque RGB color.
//
// h is hue in degrees (wrapped to [0, 360)).
// s is saturation in [0, 1].
// l is lightness in [0, 1].
//
// The conversion follows the standard six-sector algorithm described at
// https://en.wikipedia.org/wiki/HSL_and_HSV#HSL_to_RGB.
func NewColorHSL(h, s, l float64) *Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return NewColor(r+m, g+m, b+m)
}

func NewColorGrey(greyIntensity float64) *Color {
	return NewColor(greyIntensity, greyIntensity, greyIntensity)
}

// NewColorHex converts a hex RGB or RGBA string to a color.
// Hex string can contain an initial '#' or '0x' prefix.
// Without prefix the string have to be 6 or 8 hex characters long as RGBA values
// are specified in the range 0x00 (0) to 0xFF (255).
func NewColorHex(colorHex string) *Color {
	hex := strings.TrimSpace(strings.Replace(strings.Replace(colorHex, "#", "", -1), "0x", "", -1))
	if (len(hex) != 6) && (len(hex) != 8) {
		panic(fmt.Sprintf("Could not convert hex '%s' to RGB value. Illegal length %d of hex value. Expected length of 6 or 8.", colorHex, len(hex)))
	}

	r, err1 := strconv.ParseInt(hex[0:2], 16, 16)
	g, err2 := strconv.ParseInt(hex[2:4], 16, 16)
	b, err3 := strconv.ParseInt(hex[4:6], 16, 16)

	var a int64 = 255
	var err4 error = nil
	if len(hex) == 8 {
		a, err4 = strconv.ParseInt(hex[6:8], 16, 16)
	}

	if (err1 != nil) || (err2 != nil) || (err3 != nil) || (err4 != nil) {
		panic(fmt.Sprintf("Could not convert hex '%s' to RGB value.", colorHex))
	}

	return NewColorRGBA(float64(r)/255.0, float64(g)/255.0, float64(b)/255.0, float64(a)/255.0)
}

// Set copies the values of another color into this color.
func (c *Color) Set(color *Color) {
	c.R = color.R
	c.G = color.G
	c.B = color.B
	c.A = color.A
}

// Copy copies a color.
// It is a shallow copy (and deep copy at the same time)
// as color do not contain any sub structures or pointers to sub structures.
func (c *Color) Copy() *Color {
	if c == nil {
		return nil
	}

	col := *c
	return &col
}

func (c *Color) Over(src *Color) *Color {
	c.Set(Over(c, src))
	return c
}

// Over composites src over dst using Porter-Duff "over".
// src is laid over dst.
//
// Input and output colors are encoded using straight-alpha/non-premultiplied RGBA.
func Over(dst *Color, src *Color) *Color {
	x := dst.A * (1 - src.A)
	outA := src.A + x
	if outA == 0 {
		return &Color{}
	}

	aOutInv := 1.0 / outA

	outR := (src.R*src.A + dst.R*x) * aOutInv
	outG := (src.G*src.A + dst.G*x) * aOutInv
	outB := (src.B*src.A + dst.B*x) * aOutInv

	return &Color{R: outR, G: outG, B: outB, A: outA}
}

func (c *Color) ChannelAdd(color *Color) *Color {
	c.R += color.R
	c.G += color.G
	c.B += color.B
	c.A += color.A
	return c
}

func (c *Color) ChannelMultiply(color *Color) *Color {
	c.R *= color.R
	c.G *= color.G
	c.B *= color.B
	//c.A *= color.A
	return c
}

func (c *Color) ChannelAverage() float64 {
	return float64(c.R+c.G+c.B) / 3
}

func (c *Color) Divide(divider float32) *Color {
	c.R /= divider
	c.G /= divider
	c.B /= divider
	// c.A /= divider
	return c
}

func (c *Color) Multiply(factor float32) *Color {
	c.R *= factor
	c.G *= factor
	c.B *= factor
	//c.A *= factor
	return c
}

func (c *Color) Fade(destColor *Color, factor float32) *Color {
	if factor == 0.0 {
		return c.Copy()
	} else if factor == 1.0 {
		return destColor.Copy()
	}

	dstContribution := destColor.Copy().Multiply(factor)
	srcContribution := c.Copy().Multiply(1.0 - factor)

	return srcContribution.ChannelAdd(dstContribution)
}

// CloseRGB checks whether a color is close to another (within a tolerance distance in RGB space).
// No gamma is considered or expanded.
// Alpha channel is not considered, as only the color is compared.
func (c *Color) CloseRGB(compareColor *Color, delta float64) bool {
	rD := float64(c.R - compareColor.R)
	gD := float64(c.G - compareColor.G)
	bD := float64(c.B - compareColor.B)
	return math.Sqrt(rD*rD+gD*gD+bD*bD) <= delta
}

// GammaEncode (or gamma compression) converts this color with values in linear space to a new color with values in gamma space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func (c *Color) GammaEncode(gamma float64) *Color {
	return GammaEncodeColor(c, gamma)
}

// GammaDecode (or gamma expansion) converts this color with values in gamma space to a new color with values in linear space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func (c *Color) GammaDecode(gamma float64) *Color {
	return GammaDecodeColor(c, gamma)
}

// GammaEncodeSRGB (or gamma compression) converts this color with values in linear space to a new color with values in sRGB gamma space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func (c *Color) GammaEncodeSRGB() *Color {
	return GammaEncodeSRGBColor(c)
}

// GammaDecodeSRGB (or gamma expansion) converts this color with values in sRGB gamma space to a new color with values in linear space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func (c *Color) GammaDecodeSRGB() *Color {
	return GammaDecodeSRGBColor(c)
}

// GammaEncodeColor (or gamma compression) converts a color with values in linear space to a new color with values in gamma space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func GammaEncodeColor(linearColor *Color, gamma float64) *Color {
	invGamma := 1.0 / gamma
	gammaColor := &Color{
		R: gammaCalculation(linearColor.R, invGamma),
		G: gammaCalculation(linearColor.G, invGamma),
		B: gammaCalculation(linearColor.B, invGamma),
		A: linearColor.A,
	}

	return gammaColor
}

// GammaDecodeColor (or gamma expansion) converts a color with values in gamma space to a new color with values in linear space.
//
// https://blog.johnnovak.net/2016/09/21/what-every-coder-should-know-about-gamma/
func GammaDecodeColor(gammaColor *Color, gamma float64) *Color {
	linearColor := &Color{
		R: gammaCalculation(gammaColor.R, gamma),
		G: gammaCalculation(gammaColor.G, gamma),
		B: gammaCalculation(gammaColor.B, gamma),
		A: gammaColor.A,
	}
	return linearColor
}

// GammaEncodeSRGBColor (or gamma compression) converts a color with values in linear space to a new color with values in sRGB gamma space.
func GammaEncodeSRGBColor(linearColor *Color) *Color {
	gammaColor := &Color{
		R: sRGBGammaEncodeCalculation(linearColor.R),
		G: sRGBGammaEncodeCalculation(linearColor.G),
		B: sRGBGammaEncodeCalculation(linearColor.B),
		A: linearColor.A,
	}

	return gammaColor
}

// GammaDecodeSRGBColor (or gamma expansion) converts a color with values in sRGB gamma space to a new color with values in linear space.
func GammaDecodeSRGBColor(gammaColor *Color) *Color {
	linearColor := &Color{
		R: sRGBGammaDecodeCalculation(gammaColor.R),
		G: sRGBGammaDecodeCalculation(gammaColor.G),
		B: sRGBGammaDecodeCalculation(gammaColor.B),
		A: gammaColor.A,
	}
	return linearColor
}

func gammaCalculation(value float32, gamma float64) float32 {
	return float32(math.Pow(float64(value), gamma))
}

func sRGBGammaEncodeCalculation(value float32) float32 {
	if value <= 0.0031308 {
		return 12.92 * value
	}
	return float32(1.055*math.Pow(float64(value), 1.0/2.4) - 0.055)
}

func sRGBGammaDecodeCalculation(value float32) float32 {
	if value <= 0.04045 {
		return value / 12.92
	}
	return float32(math.Pow((float64(value)+0.055)/1.055, 2.4))
}
