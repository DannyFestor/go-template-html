package qrcode_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DannyFestor/go-template-html/internal/adapter/qrcode"
)

const pngDataURIPrefix = "data:image/png;base64,"

func decodedImage(t *testing.T, dataURI string) image.Image {
	t.Helper()

	encoded, found := strings.CutPrefix(dataURI, pngDataURIPrefix)
	require.True(t, found, "a PNG data URI, got %.40s", dataURI)

	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)

	decoded, err := png.Decode(bytes.NewReader(raw))
	require.NoError(t, err)

	return decoded
}

func TestDataURIHoldsASquarePNG(t *testing.T) {
	t.Parallel()

	dataURI, err := qrcode.Encoder{}.DataURI("otpauth://totp/Acme:alice@example.com?secret=GEZDGNBVGY3TQOJQ")

	require.NoError(t, err)

	bounds := decodedImage(t, dataURI).Bounds()
	assert.Equal(t, bounds.Dx(), bounds.Dy())
	assert.Positive(t, bounds.Dx())
}

func TestDataURIKeepsAWhiteQuietZoneAroundTheCode(t *testing.T) {
	t.Parallel()

	dataURI, err := qrcode.Encoder{}.DataURI("otpauth://totp/Acme:alice@example.com?secret=GEZDGNBVGY3TQOJQ")
	require.NoError(t, err)

	decoded := decodedImage(t, dataURI)
	last := decoded.Bounds().Max.X - 1

	for _, corner := range [][2]int{{0, 0}, {last, 0}, {0, last}, {last, last}} {
		assert.Equal(t, color.Gray{Y: 0xff}, color.GrayModel.Convert(decoded.At(corner[0], corner[1])))
	}
}

func TestDataURIDrawsDarkModulesInsideTheQuietZone(t *testing.T) {
	t.Parallel()

	dataURI, err := qrcode.Encoder{}.DataURI("otpauth://totp/Acme:alice@example.com?secret=GEZDGNBVGY3TQOJQ")
	require.NoError(t, err)

	decoded := decodedImage(t, dataURI)
	middle := decoded.Bounds().Dx() / 2
	dark := 0

	for x := range decoded.Bounds().Dx() {
		if color.GrayModel.Convert(decoded.At(x, middle)) == (color.Gray{Y: 0}) {
			dark++
		}
	}

	assert.Positive(t, dark)
}

func TestDifferentContentsDrawDifferentCodes(t *testing.T) {
	t.Parallel()

	first, err := qrcode.Encoder{}.DataURI("first")
	require.NoError(t, err)

	second, err := qrcode.Encoder{}.DataURI("second")
	require.NoError(t, err)

	assert.NotEqual(t, first, second)
}
