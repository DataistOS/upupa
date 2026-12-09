// upupa_backend/internal/features/storage/image.go
package storage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
)

const (
	maxImageDimension = 4096
	defaultThumbSize  = 256
)

type ImageTransformOptions struct {
	Width   int
	Height  int
	Quality int
}

func IsSupportedImage(filename string, contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	ext := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(filepathExt(filename), ".")))

	switch {
	case strings.HasPrefix(ct, "image/jpeg"), ext == "jpg", ext == "jpeg":
		return true
	case strings.HasPrefix(ct, "image/png"), ext == "png":
		return true
	case strings.HasPrefix(ct, "image/gif"), ext == "gif":
		return true
	default:
		return false
	}
}

func filepathExt(name string) string {
	idx := strings.LastIndexByte(name, '.')
	if idx == -1 {
		return ""
	}
	return name[idx:]
}

func TransformImage(data []byte, contentType string, opts ImageTransformOptions) ([]byte, string, error) {
	if opts.Width <= 0 && opts.Height <= 0 {
		return data, contentType, nil
	}
	if opts.Width > maxImageDimension || opts.Height > maxImageDimension {
		return nil, "", fmt.Errorf("requested dimensions exceed max allowed (%dpx)", maxImageDimension)
	}
	if opts.Quality <= 0 || opts.Quality > 100 {
		opts.Quality = 85
	}

	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("failed to decode image: %w", err)
	}

	srcW := img.Bounds().Dx()
	srcH := img.Bounds().Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, "", fmt.Errorf("invalid image dimensions")
	}

	targetW, targetH := computeTargetSize(srcW, srcH, opts.Width, opts.Height)
	resized := resizeBilinear(img, targetW, targetH)

	var out bytes.Buffer
	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		if err := jpeg.Encode(&out, resized, &jpeg.Options{Quality: opts.Quality}); err != nil {
			return nil, "", fmt.Errorf("failed to encode jpeg: %w", err)
		}
		return out.Bytes(), "image/jpeg", nil
	case "png":
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := enc.Encode(&out, resized); err != nil {
			return nil, "", fmt.Errorf("failed to encode png: %w", err)
		}
		return out.Bytes(), "image/png", nil
	case "gif":
		if err := gif.Encode(&out, resized, nil); err != nil {
			return nil, "", fmt.Errorf("failed to encode gif: %w", err)
		}
		return out.Bytes(), "image/gif", nil
	default:
		return data, contentType, nil
	}
}

func computeTargetSize(srcW, srcH, reqW, reqH int) (int, int) {
	if reqW > 0 && reqH > 0 {
		return reqW, reqH
	}
	if reqW > 0 {
		h := int(float64(srcH) * (float64(reqW) / float64(srcW)))
		if h < 1 {
			h = 1
		}
		return reqW, h
	}
	w := int(float64(srcW) * (float64(reqH) / float64(srcH)))
	if w < 1 {
		w = 1
	}
	return w, reqH
}

func resizeBilinear(src image.Image, dstW, dstH int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	for y := 0; y < dstH; y++ {
		gy := (float64(y)+0.5)*float64(srcH)/float64(dstH) - 0.5
		y0 := int(gy)
		if y0 < 0 {
			y0 = 0
		}
		y1 := y0 + 1
		if y1 >= srcH {
			y1 = srcH - 1
		}
		fy := gy - float64(y0)
		if fy < 0 {
			fy = 0
		}

		for x := 0; x < dstW; x++ {
			gx := (float64(x)+0.5)*float64(srcW)/float64(dstW) - 0.5
			x0 := int(gx)
			if x0 < 0 {
				x0 = 0
			}
			x1 := x0 + 1
			if x1 >= srcW {
				x1 = srcW - 1
			}
			fx := gx - float64(x0)
			if fx < 0 {
				fx = 0
			}

			c00 := src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y0)
			c10 := src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y0)
			c01 := src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y1)
			c11 := src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y1)

			interp := func(channel int) uint8 {
				v00 := float64(channelAt(c00, channel))
				v10 := float64(channelAt(c10, channel))
				v01 := float64(channelAt(c01, channel))
				v11 := float64(channelAt(c11, channel))

				top := v00*(1-fx) + v10*fx
				bot := v01*(1-fx) + v11*fx
				val := top*(1-fy) + bot*fy
				if val < 0 {
					return 0
				}
				if val > 255 {
					return 255
				}
				return uint8(val + 0.5)
			}

			dst.SetRGBA(x, y, color.RGBA{
				R: interp(0),
				G: interp(1),
				B: interp(2),
				A: interp(3),
			})
		}
	}
	return dst
}

func channelAt(c color.Color, idx int) uint8 {
	r, g, b, a := c.RGBA()
	switch idx {
	case 0:
		return uint8(r >> 8)
	case 1:
		return uint8(g >> 8)
	case 2:
		return uint8(b >> 8)
	default:
		return uint8(a >> 8)
	}
}
