package floatimage

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"pathtracer/internal/pkg/color"
	"time"

	"github.com/mrjoshuak/go-openexr/exr"
	"github.com/mrjoshuak/go-openexr/exrmeta"
)

const EXRFormat = "exr"

func decodeEXR(imageName string, r io.Reader, reader *bufio.Reader) (fimg *FloatImage, format string, err error, decoded bool) {
	if hasEXRSignature(reader) {
		if image, err, handled := readEXRFile(imageName, r, reader.Buffered()); handled {
			return image, EXRFormat, err, true
		}

		// Archive entries are streams.
		// OpenEXR needs random access to the chunks.
		data, err := io.ReadAll(reader)
		if err != nil {
			return nil, EXRFormat, fmt.Errorf("could not read image %q: %w", imageName, err), true
		}
		image, err := readEXR(imageName, bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, "", err, false
		}

		return image, EXRFormat, err, true
	}

	return nil, "", nil, false
}

func hasEXRSignature(reader *bufio.Reader) bool {
	prefix, _ := reader.Peek(len(exr.MagicNumber))
	return bytes.Equal(prefix, exr.MagicNumber)
}

// readEXRFile returns handled=false when r needs to be decoded as a stream.
func readEXRFile(name string, r io.Reader, buffered int) (image *FloatImage, err error, handled bool) {
	f, ok := r.(*os.File)
	if !ok {
		return nil, nil, false
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err, true
	}
	if !info.Mode().IsRegular() {
		return nil, nil, false
	}

	// Peek read ahead from the caller's starting offset.
	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, err, true
	}
	start := pos - int64(buffered)

	// Match the stream path's consumption of the input. ReadAt leaves this offset intact.
	end, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err, true
	}
	size := end - start
	image, err = readEXR(name, io.NewSectionReader(f, start, size), size)

	return image, err, true
}

func readEXR(name string, r io.ReaderAt, size int64) (*FloatImage, error) {
	source, err := readFlatEXRPart(r, size)
	if err != nil {
		return nil, fmt.Errorf("could not decode EXR image %q: %w", name, err)
	}

	red, green, blue := source.Planes["R"], source.Planes["G"], source.Planes["B"]
	alpha := source.Planes["A"]
	if red == nil || green == nil || blue == nil {
		colors := len(source.Channels)
		if alpha != nil {
			colors--
		}

		if colors != 1 {
			return nil, fmt.Errorf("EXR image %q needs RGB or a single grayscale channel, got %v", name, source.Channels)
		}

		for _, channel := range source.Channels {
			if channel != "A" {
				gray := source.Planes[channel]
				red, green, blue = gray, gray, gray
			}
		}
	}

	image := NewFloatImage(name, source.Width(), source.Height())
	// Planes start at the data-window minimum and follow the texture's row order.
	for i := range image.pixels {
		a := float32(1)
		if alpha != nil {
			a = alpha[i]
		}
		image.pixels[i] = color.Color{R: red[i], G: green[i], B: blue[i], A: a}
	}
	return image, nil
}

func readFlatEXRPart(r io.ReaderAt, size int64) (*exr.Image, error) {
	file, err := exr.Open(r, size)
	if err != nil {
		return nil, err
	}
	for part := range file.NumParts() {
		header := file.Header(part)
		if kind := header.Get(exr.AttrNameType); kind != nil &&
			(kind.Value == exr.PartTypeDeepScanline || kind.Value == exr.PartTypeDeepTiled) {
			continue
		}
		if err := header.Validate(); err != nil {
			return nil, err
		}
		return exr.ReadImage(file, part)
	}
	return nil, errors.New("no flat image part")
}

// EXRMetaData holds optional frame information.
// Zero-valued fields are omitted from the EXR header.
type EXRMetaData struct {
	CaptureTime time.Time
	Comments    string
	Owner       string
}

// WriteEXRImage writes linear RGB and converts the renderer's alpha hit counts to pixel coverage.
// Metadata can be nil.
func WriteEXRImage(filename string, image *FloatImage, samplesPerPixel int, metadata *EXRMetaData) error {
	if samplesPerPixel <= 0 {
		return fmt.Errorf("EXR alpha coverage requires a positive sample count, got %d", samplesPerPixel)
	}
	if !image.ContainImageData() {
		return errors.New("cannot write an empty EXR image")
	}

	file, err := os.CreateTemp(filepath.Dir(filename), ".frame-*.exr")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	writeErr := encodeEXR(file, image, samplesPerPixel, metadata)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), filename)
}

func encodeEXR(file io.WriteSeeker, image *FloatImage, samplesPerPixel int, metadata *EXRMetaData) error {
	header := exr.NewScanlineHeader(image.Width, image.Height)
	if metadata != nil {
		if metadata.Owner != "" {
			exrmeta.SetOwner(header, metadata.Owner)
		}
		if metadata.Comments != "" {
			exrmeta.SetComments(header, metadata.Comments)
		}
		if !metadata.CaptureTime.IsZero() {
			exrmeta.SetCapDate(header, metadata.CaptureTime.Format("2006:01:02 15:04:05"))
			_, secondsEastOfUTC := metadata.CaptureTime.Zone()
			// OpenEXR defines utcOffset as the seconds to add to local time to obtain UTC.
			exrmeta.SetUTCOffset(header, float32(-secondsEastOfUTC))
		}
	}

	header.SetCompression(exr.CompressionZIP)
	channels := exr.NewChannelList()
	for _, name := range []string{"R", "G", "B", "A"} {
		channels.Add(exr.NewChannel(name, exr.PixelTypeFloat))
	}
	channels.SortByName()
	header.SetChannels(channels)

	buffer, _, err := exr.AllocateChannelsLimit(channels, header.DataWindow(), int64(len(image.pixels))*16)
	if err != nil {
		return err
	}

	red, green, blue, alpha := buffer.Get("R"), buffer.Get("G"), buffer.Get("B"), buffer.Get("A")
	for y := range image.Height {
		for x := range image.Width {
			pixel := image.GetPixel(x, y)
			red.SetFloat32(x, y, pixel.R)
			green.SetFloat32(x, y, pixel.G)
			blue.SetFloat32(x, y, pixel.B)
			alpha.SetFloat32(x, y, pixel.A/float32(samplesPerPixel))
		}
	}

	writer, err := exr.NewScanlineWriter(file, header)
	if err != nil {
		return err
	}

	writer.SetFrameBuffer(buffer)
	if err = writer.WritePixels(0, image.Height-1); err != nil {
		return err
	}

	return writer.Close()
}
