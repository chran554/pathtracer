package floatimage

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mrjoshuak/go-openexr/exr"
	"github.com/stretchr/testify/require"
)

// TestConvertEXRToPNG verifies that converting the EXR texture to PNG preserves its dimensions.
// t reports test failures.
func TestConvertEXRToPNG(t *testing.T) {
	// Arrange
	const pngPath = "converted exr.png"
	sourceImage := LoadOrPanic("../../../textures/PBR/NightEnvironmentHDRI001_4K/NightEnvironmentHDRI001_4K_HDR 02.exr")

	// Act
	WritePngImage(pngPath, sourceImage)

	// Assert
	pngFile, err := os.Open(pngPath)
	require.NoError(t, err)
	defer pngFile.Close()

	config, err := png.DecodeConfig(pngFile)
	require.NoError(t, err)
	require.Equal(t, sourceImage.Width, config.Width)
	require.Equal(t, sourceImage.Height, config.Height)
}

// TestWriteEXRImageOptionalMetadata verifies that the EXR header contains only the supplied optional attributes.
// t runs the metadata subtests and reports failures.
func TestWriteEXRImageOptionalMetadata(t *testing.T) {
	// Arrange
	frame := NewFloatImage("frame", 1, 1)

	// Each case pairs the supplied metadata with the optional attributes expected in the header.
	testCases := []struct {
		name               string
		metadata           *EXRMetaData
		expectedAttributes map[string]any // expectedAttributes lists the values to check. Unlisted optional attributes must be absent.
	}{
		{name: "nil"},
		{name: "empty", metadata: &EXRMetaData{}},
		{
			name:               "owner only",
			metadata:           &EXRMetaData{Owner: "Pathtracer"},
			expectedAttributes: map[string]any{"owner": "Pathtracer"},
		},
		{
			name:               "comments only",
			metadata:           &EXRMetaData{Comments: "first\nsecond"},
			expectedAttributes: map[string]any{"comments": "first\nsecond"},
		},
		{
			name:               "capture time in UTC",
			metadata:           &EXRMetaData{CaptureTime: time.Date(2026, 6, 4, 12, 30, 0, 0, time.UTC)},
			expectedAttributes: map[string]any{"capDate": "2026:06:04 12:30:00", "utcOffset": float32(0)},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			exrPath := filepath.Join(t.TempDir(), "frame.exr")

			// Act
			err := WriteEXRImage(exrPath, frame, 1, testCase.metadata)

			// Assert
			require.NoError(t, err)
			file, err := exr.OpenFile(exrPath)
			require.NoError(t, err)
			defer file.Close()
			require.True(t, file.IsComplete())

			header := file.Header(0)
			for _, attributeName := range []string{"owner", "comments", "capDate", "utcOffset"} {
				attribute := header.Get(attributeName)
				if expectedValue, expected := testCase.expectedAttributes[attributeName]; expected {
					require.NotNil(t, attribute, attributeName)
					require.Equal(t, expectedValue, attribute.Value, attributeName)
				} else {
					require.Nil(t, attribute, attributeName)
				}
			}
		})
	}
}
