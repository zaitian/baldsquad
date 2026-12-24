package handlers

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"
)

// compressImage downscales oversized JPEG/PNG images to maxWidth and re-encodes
// them to reduce bandwidth. GIF/WebP and undecodable data are returned unchanged.
func compressImage(data []byte, contentType string, maxWidth, quality int) ([]byte, string) {
	if contentType != "image/jpeg" && contentType != "image/png" {
		return data, contentType
	}
	if maxWidth <= 0 {
		maxWidth = 1600
	}
	if quality <= 0 || quality > 100 {
		quality = 82
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data, contentType
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return data, contentType
	}
	var out image.Image = src
	resized := false
	if width > maxWidth {
		newHeight := height * maxWidth / width
		if newHeight < 1 {
			newHeight = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, maxWidth, newHeight))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
		out = dst
		resized = true
	}

	var buf bytes.Buffer
	switch contentType {
	case "image/jpeg":
		if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: quality}); err != nil {
			return data, contentType
		}
	case "image/png":
		encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := encoder.Encode(&buf, out); err != nil {
			return data, contentType
		}
	}
	if buf.Len() == 0 {
		return data, contentType
	}
	if !resized && buf.Len() >= len(data) {
		return data, contentType
	}
	return buf.Bytes(), contentType
}
