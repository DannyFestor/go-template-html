package qrcode

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

const (
	imageSide     = 192
	quietZoneSide = 16
)

type Encoder struct{}

func (Encoder) DataURI(content string) (string, error) {
	code, err := qr.Encode(content, qr.M, qr.Auto)
	if err != nil {
		return "", fmt.Errorf("encode the QR code: %w", err)
	}

	scaled, err := barcode.Scale(code, imageSide, imageSide)
	if err != nil {
		return "", fmt.Errorf("scale the QR code: %w", err)
	}

	var encoded bytes.Buffer

	err = png.Encode(&encoded, withQuietZone(scaled))
	if err != nil {
		return "", fmt.Errorf("encode the QR code as a PNG: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes()), nil
}

func withQuietZone(code image.Image) image.Image {
	side := code.Bounds().Dx() + quietZoneSide + quietZoneSide
	padded := image.NewGray(image.Rect(0, 0, side, side))

	draw.Draw(padded, padded.Bounds(), image.NewUniform(color.White), image.Pt(0, 0), draw.Src)
	draw.Draw(padded, code.Bounds().Add(image.Pt(quietZoneSide, quietZoneSide)), code, code.Bounds().Min, draw.Src)

	return padded
}
