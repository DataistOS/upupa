// upupa_backend/internal/features/storage/image_test.go
package storage

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 120, G: 180, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}
	return buf.Bytes()
}

func TestIsSupportedImage(t *testing.T) {
	if !IsSupportedImage("photo.png", "image/png") {
		t.Fatal("expected png to be supported")
	}
	if !IsSupportedImage("photo.jpg", "image/jpeg") {
		t.Fatal("expected jpg to be supported")
	}
	if !IsSupportedImage("anim.gif", "image/gif") {
		t.Fatal("expected gif to be supported")
	}
	if IsSupportedImage("archive.zip", "application/zip") {
		t.Fatal("expected zip not to be supported")
	}
}

func TestTransformImage_ResizeAndConstraints(t *testing.T) {
	raw := makeTestPNG(t, 200, 100)

	out, ct, err := TransformImage(raw, "image/png", ImageTransformOptions{Width: 100})
	if err != nil {
		t.Fatalf("TransformImage width-only failed: %v", err)
	}
	if ct != "image/png" {
		t.Fatalf("expected image/png, got %q", ct)
	}

	decoded, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("failed to decode transformed image: %v", err)
	}
	if decoded.Bounds().Dx() != 100 || decoded.Bounds().Dy() != 50 {
		t.Fatalf("expected 100x50, got %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}

	if _, _, err := TransformImage(raw, "image/png", ImageTransformOptions{Width: maxImageDimension + 1}); err == nil {
		t.Fatal("expected error when width exceeds maxImageDimension")
	}
}
